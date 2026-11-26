package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// The cross-origin headers are written by a middleware that runs on every
// request the router accepts, including the ones no route claims, and it
// short-circuits the preflight itself rather than letting a route answer it.
// The guard below it rejects with a body whose wording predates the migration.

const (
	guardMissingToken = `{"status":false,"message":"failed proses request","error":"token not found"}`
	corsAllowMethods  = "POST, HEAD, PATCH, OPTIONS, GET, PUT, DELETE"
	corsAllowHeaders  = "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With"
)

func req(t *testing.T, method, target string, headers map[string]string) response {
	t.Helper()
	return do_(t, newTestRouter(t), method, target, "", headers)
}

// --- the four headers, by value, on an ordinary response ---

func TestCORS_AllowOriginIsAWildcard(t *testing.T) {
	require.Equal(t, "*", req(t, http.MethodGet, "/api/user", nil).header.Get("Access-Control-Allow-Origin"))
}

func TestCORS_AllowCredentialsIsTrue(t *testing.T) {
	require.Equal(t, "true", req(t, http.MethodGet, "/api/user", nil).header.Get("Access-Control-Allow-Credentials"))
}

func TestCORS_AllowHeadersIsTheFixedList(t *testing.T) {
	require.Equal(t, corsAllowHeaders, req(t, http.MethodGet, "/api/user", nil).header.Get("Access-Control-Allow-Headers"))
}

func TestCORS_AllowMethodsIsTheFixedListInItsOwnOrder(t *testing.T) {
	require.Equal(t, corsAllowMethods, req(t, http.MethodGet, "/api/user", nil).header.Get("Access-Control-Allow-Methods"))
}

func TestCORS_AllowMethodsIsNotSorted(t *testing.T) {
	require.Equal(t, "POST", req(t, http.MethodGet, "/api/user", nil).header.Get("Access-Control-Allow-Methods")[:4])
}

// --- they are present on every shape of response ---

func TestCORS_PresentOnASuccessfulListing(t *testing.T) {
	requireCORS(t, req(t, http.MethodGet, "/api/user", nil).header)
}

func TestCORS_PresentOnAnUnmatchedPath(t *testing.T) {
	requireCORS(t, req(t, http.MethodGet, "/nope", nil).header)
}

func TestCORS_PresentOnAWrongMethod(t *testing.T) {
	requireCORS(t, req(t, http.MethodPost, "/api/user", nil).header)
}

func TestCORS_PresentOnAnAuthFailure(t *testing.T) {
	requireCORS(t, req(t, http.MethodGet, "/api/user/me", nil).header)
}

func TestCORS_PresentOnABadRequest(t *testing.T) {
	requireCORS(t, do_(t, newTestRouter(t), http.MethodPost, "/api/auth/login", `{`,
		map[string]string{"Content-Type": "application/json"}).header)
}

func TestCORS_PresentOnAServerError(t *testing.T) {
	requireCORS(t, req(t, http.MethodPost, "/api/auth/logout", nil).header)
}

func TestCORS_PresentOnAMissingStaticFile(t *testing.T) {
	requireCORS(t, req(t, http.MethodGet, "/assets/nope.css", nil).header)
}

func TestCORS_AbsentOnlyOnARedirect(t *testing.T) {
	requireNoCORS(t, req(t, http.MethodGet, "/api/user/", nil).header)
}

// --- the preflight is answered by the middleware, not by a route ---

func TestCORS_PreflightOnAKnownPathIsNoContent(t *testing.T) {
	require.Equal(t, http.StatusNoContent, req(t, http.MethodOptions, "/api/user", nil).status)
}

func TestCORS_PreflightOnAnUnknownPathIsAlsoNoContent(t *testing.T) {
	require.Equal(t, http.StatusNoContent, req(t, http.MethodOptions, "/nope", nil).status)
}

func TestCORS_PreflightOnAGuardedPathIsNotAnAuthFailure(t *testing.T) {
	require.Equal(t, http.StatusNoContent, req(t, http.MethodOptions, "/api/user/me", nil).status)
}

func TestCORS_PreflightCarriesAnEmptyBody(t *testing.T) {
	require.Empty(t, req(t, http.MethodOptions, "/api/user", nil).body)
}

func TestCORS_PreflightDeclaresNoMediaType(t *testing.T) {
	require.Empty(t, req(t, http.MethodOptions, "/api/user", nil).header.Get("Content-Type"))
}

func TestCORS_PreflightStillCarriesTheFourHeaders(t *testing.T) {
	requireCORS(t, req(t, http.MethodOptions, "/api/user", nil).header)
}

func TestCORS_PreflightOffersNoAllowHeader(t *testing.T) {
	require.Empty(t, req(t, http.MethodOptions, "/api/user", nil).header.Get("Allow"))
}

func TestCORS_PreflightIgnoresTheRequestedMethod(t *testing.T) {
	r := req(t, http.MethodOptions, "/api/user", map[string]string{
		"Origin": "https://x.invalid", "Access-Control-Request-Method": "DELETE"})
	require.Equal(t, http.StatusNoContent, r.status)
	require.Equal(t, corsAllowMethods, r.header.Get("Access-Control-Allow-Methods"))
}

func TestCORS_PreflightIgnoresTheRequestedHeaders(t *testing.T) {
	r := req(t, http.MethodOptions, "/api/user", map[string]string{
		"Access-Control-Request-Headers": "x-demo"})
	require.Equal(t, corsAllowHeaders, r.header.Get("Access-Control-Allow-Headers"))
}

func TestCORS_AnOriginHeaderDoesNotChangeTheAnswer(t *testing.T) {
	plain := req(t, http.MethodGet, "/api/user", nil)
	withOrigin := req(t, http.MethodGet, "/api/user", map[string]string{"Origin": "https://x.invalid"})
	require.Equal(t, plain.header.Get("Access-Control-Allow-Origin"), withOrigin.header.Get("Access-Control-Allow-Origin"))
}

func TestCORS_NoVaryHeaderIsEmitted(t *testing.T) {
	require.Empty(t, req(t, http.MethodGet, "/api/user", nil).header.Get("Vary"))
}

func TestCORS_NoMaxAgeIsEmitted(t *testing.T) {
	require.Empty(t, req(t, http.MethodOptions, "/api/user", nil).header.Get("Access-Control-Max-Age"))
}

func TestCORS_NoExposeHeadersIsEmitted(t *testing.T) {
	require.Empty(t, req(t, http.MethodGet, "/api/user", nil).header.Get("Access-Control-Expose-Headers"))
}

// --- the guard's rejection is byte-exact ---

func TestGuard_MissingCredentialBodyIsByteExact(t *testing.T) {
	require.Equal(t, guardMissingToken, req(t, http.MethodGet, "/api/user/me", nil).body)
}

func TestGuard_MissingCredentialStatusIsUnauthorized(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, req(t, http.MethodGet, "/api/user/me", nil).status)
}

func TestGuard_MissingCredentialDeclaresJSON(t *testing.T) {
	require.Equal(t, "application/json; charset=utf-8", req(t, http.MethodGet, "/api/user/me", nil).header.Get("Content-Type"))
}

func TestGuard_MissingCredentialKeepsTheLegacyWording(t *testing.T) {
	require.Contains(t, req(t, http.MethodGet, "/api/user/me", nil).body, `"message":"failed proses request"`)
}

func TestGuard_MissingCredentialReportsStatusFalse(t *testing.T) {
	require.Contains(t, req(t, http.MethodGet, "/api/user/me", nil).body, `"status":false`)
}

func TestGuard_MissingCredentialBodyHasNoTrailingNewline(t *testing.T) {
	require.NotContains(t, req(t, http.MethodGet, "/api/user/me", nil).body, "\n")
}

func TestGuard_AnEmptyAuthorizationHeaderIsAMissingCredential(t *testing.T) {
	require.Equal(t, guardMissingToken, req(t, http.MethodGet, "/api/user/me",
		map[string]string{"Authorization": ""}).body)
}

func TestGuard_AnUnparsableCredentialIsRejected(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, req(t, http.MethodGet, "/api/user/me",
		map[string]string{"Authorization": "Bearer nonsense"}).status)
}

func TestGuard_ACredentialWithoutASchemeIsRejected(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, req(t, http.MethodGet, "/api/user/me",
		map[string]string{"Authorization": "nonsense"}).status)
}

func TestGuard_TheGuardProtectsTheUpdateRoute(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, req(t, http.MethodPut, "/api/user/"+seededUserID, nil).status)
}

func TestGuard_TheGuardProtectsTheDeleteRoute(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, req(t, http.MethodDelete, "/api/user/"+seededUserID, nil).status)
}

func TestGuard_TheListingIsNotGuarded(t *testing.T) {
	require.Equal(t, http.StatusOK, req(t, http.MethodGet, "/api/user", nil).status)
}

func TestGuard_TheLoginRouteIsNotGuarded(t *testing.T) {
	require.NotEqual(t, http.StatusUnauthorized, do_(t, newTestRouter(t), http.MethodPost, "/api/auth/login",
		`{"email":"user1234@gmail.com","password":"x"}`, map[string]string{"Content-Type": "application/json"}).status)
}

func TestGuard_AValidCredentialReachesTheHandler(t *testing.T) {
	server := newTestRouter(t)
	token := newTestToken(t, seededUserID)
	r := do_(t, server, http.MethodGet, "/api/user/me", "", map[string]string{"Authorization": "Bearer " + token})
	require.Equal(t, http.StatusOK, r.status)
}

func TestGuard_AValidCredentialStillGetsTheCrossOriginHeaders(t *testing.T) {
	server := newTestRouter(t)
	token := newTestToken(t, seededUserID)
	r := do_(t, server, http.MethodGet, "/api/user/me", "", map[string]string{"Authorization": "Bearer " + token})
	requireCORS(t, r.header)
}

func TestGuard_TheRejectionNeverReachesTheHandler(t *testing.T) {
	require.NotContains(t, req(t, http.MethodGet, "/api/user/me", nil).body, "success")
}
