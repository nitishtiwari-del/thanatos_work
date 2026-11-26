package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The request-decoding surface is the other half of the public interface that
// no handler writes: which decoder a Content-Type selects, and what the failure
// text reads like when that decoder rejects the payload.

func TestAuthRoutes_EveryEndpointIsRegisteredForPost(t *testing.T) {
	server := newTestRouter(t)

	paths := []string{
		"/api/auth/register",
		"/api/auth/login",
		"/api/auth/refresh",
		"/api/auth/logout",
		"/api/auth/send-verification-email",
		"/api/auth/verify-email",
		"/api/auth/send-password-reset",
		"/api/auth/reset-password",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			res := post(t, server, path, "application/json", `{}`)

			assert.NotEqual(t, http.StatusNotFound, res.status)
			assert.NotEqual(t, "404 page not found", res.body)
		})
	}
}

func TestAuthRoutes_EndpointsAreNotServedOnOtherMethods(t *testing.T) {
	server := newTestRouter(t)

	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			req := newRequest(method, "/api/auth/login", "", "")
			res := serve(server, req)

			assert.Equal(t, http.StatusNotFound, res.status)
			assert.Equal(t, "404 page not found", res.body)
		})
	}
}

func TestAuthRoutes_LogoutIsUnguardedAndFailsWithABodilessServerError(t *testing.T) {
	server := newTestRouter(t)

	// The route carries no guard, yet the handler reads the subject of the
	// request, so the read panics and the recovery middleware answers with a
	// status and nothing else.
	res := post(t, server, "/api/auth/logout", "application/json", `{"refresh_token":"x"}`)

	assert.Equal(t, http.StatusInternalServerError, res.status)
	assert.Empty(t, res.body)
	assert.Empty(t, res.header.Get("Content-Type"))
}

func TestAuthRoutes_RefreshIsTheOnlyEndpointThatAnswersUnauthorized(t *testing.T) {
	server := newTestRouter(t)

	res := post(t, server, "/api/auth/refresh", "application/json", `{"refresh_token":"unknown"}`)

	require.Equal(t, http.StatusUnauthorized, res.status)
	assert.Contains(t, res.body, `"message":"failed refresh token"`)

	other := post(t, server, "/api/auth/login", "application/json", `{"email":"a@b.co","password":"password"}`)
	assert.Equal(t, http.StatusBadRequest, other.status)
}

func TestAuthRoutes_JSONDecodingErrorsAreReportedVerbatim(t *testing.T) {
	server := newTestRouter(t)

	tests := []struct {
		name  string
		body  string
		error string
	}{
		{"an empty body", "", "EOF"},
		{"a truncated document", "{", "unexpected EOF"},
		{"a value of the wrong type", `{"email":1,"password":"secret12"}`, "json: cannot unmarshal number into Go struct field UserLoginRequest.email of type string"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := post(t, server, "/api/auth/login", "application/json", tc.body)

			assert.Equal(t, http.StatusBadRequest, res.status)
			assert.Equal(t, "application/json; charset=utf-8", res.header.Get("Content-Type"))
			assert.Contains(t, res.body, `"message":"failed get data from body"`)
			assert.Contains(t, res.body, tc.error)
		})
	}
}

func TestAuthRoutes_AnUnknownContentTypeFallsBackToFormDecoding(t *testing.T) {
	server := newTestRouter(t)

	// There is no 415 anywhere in this interface: an unrecognised media type
	// decodes as a form, so the failure surfaces as a validation error naming
	// the fields that never arrived.
	for _, contentType := range []string{"", "text/plain", "application/octet-stream"} {
		t.Run("content type "+contentType, func(t *testing.T) {
			res := post(t, server, "/api/auth/login", contentType, "x")

			assert.Equal(t, http.StatusBadRequest, res.status)
			assert.Contains(t, res.body, "Field validation for 'Email' failed on the 'required' tag")
			assert.Contains(t, res.body, "Field validation for 'Password' failed on the 'required' tag")
		})
	}
}

func TestAuthRoutes_FormEncodedBodiesAreAccepted(t *testing.T) {
	server := newTestRouter(t)

	res := post(t, server, "/api/auth/login", "application/x-www-form-urlencoded", "email=a@b.co&password=secret12")

	// The credentials are wrong, but decoding succeeded, so the failure is the
	// service's and not the decoder's.
	assert.Equal(t, http.StatusBadRequest, res.status)
	assert.Contains(t, res.body, `"message":"failed login"`)
}

func TestAuthRoutes_EachMediaTypeSelectsItsOwnDecoder(t *testing.T) {
	server := newTestRouter(t)

	tests := []struct {
		contentType string
		error       string
	}{
		{"application/xml", "EOF"},
		{"text/xml", "EOF"},
		{"application/toml", "toml: expected = after a key, but the document ends there"},
		{"application/x-protobuf", "obj is not ProtoMessage"},
		{"application/bson", "EOF"},
		{"application/x-msgpack", "msgpack decode error"},
		{"application/msgpack", "msgpack decode error"},
	}

	for _, tc := range tests {
		t.Run(tc.contentType, func(t *testing.T) {
			res := post(t, server, "/api/auth/login", tc.contentType, "x")

			assert.Equal(t, http.StatusBadRequest, res.status)
			assert.Contains(t, res.body, `"message":"failed get data from body"`)
			assert.Contains(t, res.body, tc.error)
		})
	}
}

func TestAuthRoutes_AYamlBodyIsDecodedByTheYamlDecoder(t *testing.T) {
	server := newTestRouter(t)

	res := post(t, server, "/api/auth/login", "application/yaml", "x")

	assert.Equal(t, http.StatusBadRequest, res.status)
	assert.Contains(t, res.body, "string was used where mapping is expected")
}

func TestAuthRoutes_ContentTypeParametersAreIgnored(t *testing.T) {
	server := newTestRouter(t)

	// Only the media type selects the decoder; anything after the semicolon is
	// discarded, so this is still the JSON decoder reporting a truncated body.
	res := post(t, server, "/api/auth/login", "application/json; charset=utf-8", "{")

	assert.Equal(t, http.StatusBadRequest, res.status)
	assert.Contains(t, res.body, "unexpected EOF")
}

func TestAuthRoutes_RegisterRejectsAPayloadThatFailsItsBindingTags(t *testing.T) {
	server := newTestRouter(t)

	tests := []struct {
		name string
		body string
		tag  string
	}{
		{"a malformed address", `{"name":"n","email":"not-an-email","telp_number":"08123456789","password":"secret12"}`, "'email' tag"},
		{"a password below the minimum", `{"name":"n","email":"a@b.co","telp_number":"08123456789","password":"short"}`, "'min' tag"},
		{"a missing field", `{"email":"a@b.co","telp_number":"08123456789","password":"secret12"}`, "'required' tag"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := post(t, server, "/api/auth/register", "application/json", tc.body)

			assert.Equal(t, http.StatusBadRequest, res.status)
			assert.Contains(t, res.body, `"message":"failed get data from body"`)
			assert.Contains(t, res.body, tc.tag)
		})
	}
}

func TestAuthRoutes_TheStandaloneValidatorNeverRejectsAnything(t *testing.T) {
	server := newTestRouter(t)

	// The controllers call a second validator after decoding, but its rules are
	// declared under a tag the DTOs do not carry, so it accepts every payload
	// that got past the decoder and its failure branch is unreachable. A
	// payload that satisfies the binding tags therefore reaches the service.
	res := post(t, server, "/api/auth/register", "application/json",
		`{"name":"n","email":"a@b.co","telp_number":"08123456789","password":"secret12"}`)

	assert.NotContains(t, res.body, "Validation failed")
}

func TestAuthRoutes_TheRemainingEndpointsRejectAMalformedBody(t *testing.T) {
	server := newTestRouter(t)

	paths := []string{
		"/api/auth/send-verification-email",
		"/api/auth/verify-email",
		"/api/auth/send-password-reset",
		"/api/auth/reset-password",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			res := post(t, server, path, "application/json", "{")

			assert.Equal(t, http.StatusBadRequest, res.status)
			assert.Contains(t, res.body, `"message":"failed get data from body"`)
			assert.Contains(t, res.body, "unexpected EOF")
		})
	}
}
