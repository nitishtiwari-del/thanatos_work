package utils

import (
	"fmt"
	"net/http"

	"gopkg.in/go-playground/validator.v9"
)

// HTTPError carries the status code a request must be answered with together
// with the message describing why.
type HTTPError struct {
	Code    int
	Message interface{}
}

// NewHTTPError builds an HTTPError for the given status code, defaulting the
// message to the standard text of that code.
func NewHTTPError(code int, message ...interface{}) *HTTPError {
	e := &HTTPError{Code: code, Message: http.StatusText(code)}
	if len(message) > 0 {
		e.Message = message[0]
	}
	return e
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("code=%d, message=%v", e.Code, e.Message)
}

// ErrUnsupportedMediaType reports a request body in a format the API does not
// know how to decode.
var ErrUnsupportedMediaType = NewHTTPError(http.StatusUnsupportedMediaType)

type Error struct {
	Errors map[string]interface{} `json:"errors"`
}

func NewError(err error) Error {
	e := Error{}
	e.Errors = make(map[string]interface{})
	switch v := err.(type) {
	case *HTTPError:
		e.Errors["body"] = v.Message
	default:
		e.Errors["body"] = v.Error()
	}
	return e
}

func NewValidatorError(err error) Error {
	e := Error{}
	e.Errors = make(map[string]interface{})
	errs := err.(validator.ValidationErrors)
	for _, v := range errs {
		e.Errors[v.Field()] = fmt.Sprintf("%v", v.Tag())
	}
	return e
}

func AccessForbidden() Error {
	e := Error{}
	e.Errors = make(map[string]interface{})
	e.Errors["body"] = "access forbidden"
	return e
}

func NotFound() Error {
	e := Error{}
	e.Errors = make(map[string]interface{})
	e.Errors["body"] = "resource not found"
	return e
}
