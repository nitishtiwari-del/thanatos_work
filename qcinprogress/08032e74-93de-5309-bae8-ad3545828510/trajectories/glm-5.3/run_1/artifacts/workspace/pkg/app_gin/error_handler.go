package app_gin

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"reflect"
	"strconv"
	"time"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/ginhttp"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/invopop/validation"
	"github.com/valyala/fasthttp"
)

var (
	// ErrAuthenticationRequired is the error message of an unauthenticated request.
	ErrAuthenticationRequired = errors.New("authentication required")
	// ErrResourceNotFound is the error message of an unknown resource.
	ErrResourceNotFound = errors.New("resource not found")
	// ErrMalformedJSON is the error message of a malformed JSON request body.
	ErrMalformedJSON = errors.New("malformed JSON request body")
	// ErrValidationFailed is the error message of a request that failed validation.
	ErrValidationFailed = errors.New("request validation failed")
	// ErrInvalidMultipart is the error message of an invalid multipart/form-data request.
	ErrInvalidMultipart = errors.New("invalid multipart/form-data request")
	// ErrInvalidPathParameter is the error message of an invalid path parameter.
	ErrInvalidPathParameter = errors.New("invalid path parameter: expected number")
	// ErrMissingOrMalformatJWT is the error message of a missing or malformed JWT.
	ErrMissingOrMalformatJWT = errors.New("Missing or malformed JWT")
)

// errorHandler handles application errors and returns the appropriate HTTP
// response. It is called for the errors of the middleware chain and of the
// routing (unknown route, wrong method) and for recovered panics.
func errorHandler(err error, c *gin.Context) {
	if c.Writer.Written() {
		log.Printf("[HTTP ERROR] response already committed, cannot render %v", err)
		return
	}

	var jwtErr *jwt.ValidationError
	if errors.As(err, &jwtErr) || errors.Is(err, ErrMissingOrMalformatJWT) {
		response.ErrorBuilder(response.Unauthorized(ErrAuthenticationRequired)).Send(c)
		return
	}

	var httpErr *ginhttp.HTTPError
	if errors.As(err, &httpErr) {
		switch httpErr.Code {
		case http.StatusNotFound:
			response.ErrorBuilder(response.NotFound(ErrResourceNotFound)).Send(c)
		default:
			response.ErrorBuilder(err).Send(c)
		}

		return
	}

	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		response.ErrorBuilder(response.BadRequest(ErrInvalidPathParameter)).Send(c)
		return
	}

	var appErr *response.AppError
	if errors.As(err, &appErr) {
		response.ErrorBuilder(appErr).Send(c)
		return
	}

	var validationErr validation.Errors
	if errors.As(err, &validationErr) {
		response.ErrorBuilder(response.BadRequest(ErrValidationFailed)).Send(c)
		return
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		response.ErrorBuilder(response.BadRequest(ErrMalformedJSON)).Send(c)
		return
	}

	var unmarshalErr *json.UnmarshalTypeError
	if errors.As(err, &unmarshalErr) {
		field := unmarshalErr.Field
		if field == "" {
			field = "<unknown>"
		}

		response.ErrorBuilder(
			response.BadRequest(
				fmt.Errorf(
					`invalid value for field "%s": expected %s`,
					field,
					expectedType(unmarshalErr.Type),
				),
			),
		).Send(c)

		return
	}

	var timeErr *time.ParseError
	if errors.As(err, &timeErr) {
		value := timeErr.Value
		if value == "" {
			value = "empty string"
		}

		response.ErrorBuilder(
			response.BadRequest(
				fmt.Errorf(
					`invalid datetime "%s": expected ISO 8601 (RFC 3339), e.g. 2026-07-04T15:30:00Z`,
					value,
				),
			),
		).Send(c)

		return
	}

	if errors.Is(err, fasthttp.ErrNoMultipartForm) {
		response.ErrorBuilder(response.BadRequest(ErrInvalidMultipart)).Send(c)
		return
	}

	var netErr *net.OpError
	if errors.As(err, &netErr) {
		log.Fatalf("unable to establish TCP connection to %s", netErr.Addr)
	}

	response.ErrorBuilder(err).Send(c)
}

// expectedType returns a human-readable type name.
func expectedType(t reflect.Type) string {
	if t == reflect.TypeFor[time.Time]() {
		return "ISO 8601 datetime (RFC 3339)"
	}

	switch t.Kind() {
	case reflect.Bool:
		return "boolean"

	case reflect.String:
		return "string"

	case reflect.Int,
		reflect.Int8,
		reflect.Int16,
		reflect.Int32,
		reflect.Int64,
		reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64,
		reflect.Float32,
		reflect.Float64:
		return "number"

	case reflect.Slice, reflect.Array:
		return "array"

	case reflect.Map, reflect.Struct:
		return "object"

	default:
		return t.String()
	}
}
