// Package httperror provides the HTTP error type used by the delivery layer to
// carry a status code together with a human readable message. The formatting of
// the resulting error text is part of the HTTP contract of the service, so it is
// kept stable across HTTP engines.
package httperror

import (
	"fmt"
	"net/http"
)

// HTTPError represents an error that carries an HTTP status code.
type HTTPError struct {
	Code     int
	Message  any
	Internal error // Stores the error returned by an external dependency.
}

// Commonly used HTTP errors.
var (
	ErrNotFound             = NewHTTPError(http.StatusNotFound)             // HTTP 404 Not Found
	ErrMethodNotAllowed     = NewHTTPError(http.StatusMethodNotAllowed)     // HTTP 405 Method Not Allowed
	ErrUnsupportedMediaType = NewHTTPError(http.StatusUnsupportedMediaType) // HTTP 415 Unsupported Media Type
)

// NewHTTPError creates a new HTTPError instance. When no message is given the
// standard status text of the code is used.
func NewHTTPError(code int, message ...any) *HTTPError {
	he := &HTTPError{Code: code, Message: http.StatusText(code)}
	if len(message) > 0 {
		he.Message = message[0]
	}

	return he
}

// Error makes it compatible with the `error` interface.
func (he *HTTPError) Error() string {
	if he.Internal == nil {
		return fmt.Sprintf("code=%d, message=%v", he.Code, he.Message)
	}

	return fmt.Sprintf("code=%d, message=%v, internal=%v", he.Code, he.Message, he.Internal)
}

// SetInternal sets the underlying error of the HTTPError.
func (he *HTTPError) SetInternal(err error) *HTTPError {
	he.Internal = err

	return he
}

// Unwrap satisfies the error wrapper interface.
func (he *HTTPError) Unwrap() error { return he.Internal }
