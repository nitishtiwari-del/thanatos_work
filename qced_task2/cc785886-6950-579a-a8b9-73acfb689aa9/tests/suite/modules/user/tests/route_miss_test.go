package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// The previous framework answered every unrouted request from one tiny handler:
// a plain-text page with no charset, no sniffing guard and no trailing newline,
// and it never produced a 405 because method-not-allowed handling was left off.
// The replacement router's defaults differ on all four points, so each is pinned
// separately.

const notFoundBody = "404 page not found"

func missed(t *testing.T, method, target string) response {
	t.Helper()
	return do_(t, newTestRouter(t), method, target, "", nil)
}

// --- the body is one fixed string of eighteen bytes ---

func TestRouteMiss_UnknownPathBodyIsTheFixedString(t *testing.T) {
	require.Equal(t, notFoundBody, missed(t, http.MethodGet, "/nope").body)
}

func TestRouteMiss_UnknownPathBodyIsEighteenBytes(t *testing.T) {
	require.Len(t, missed(t, http.MethodGet, "/nope").body, 18)
}

func TestRouteMiss_UnknownPathBodyHasNoTrailingNewline(t *testing.T) {
	require.NotContains(t, missed(t, http.MethodGet, "/nope").body, "\n")
}

func TestRouteMiss_UnknownPathStatusIs404(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/nope").status)
}

// --- the media type is plain text with no charset parameter ---

func TestRouteMiss_ContentTypeIsPlainText(t *testing.T) {
	require.Equal(t, "text/plain", missed(t, http.MethodGet, "/nope").header.Get("Content-Type"))
}

func TestRouteMiss_ContentTypeCarriesNoCharset(t *testing.T) {
	require.NotContains(t, missed(t, http.MethodGet, "/nope").header.Get("Content-Type"), "charset")
}

func TestRouteMiss_NoSniffGuardIsNotSet(t *testing.T) {
	require.Empty(t, missed(t, http.MethodGet, "/nope").header.Get("X-Content-Type-Options"))
}

func TestRouteMiss_NoAllowHeaderIsOffered(t *testing.T) {
	require.Empty(t, missed(t, http.MethodGet, "/nope").header.Get("Allow"))
}

// --- the cross-origin headers are present even though no route ran ---

func TestRouteMiss_CrossOriginHeadersArePresent(t *testing.T) {
	requireCORS(t, missed(t, http.MethodGet, "/nope").header)
}

func TestRouteMiss_NoSessionCookieIsWritten(t *testing.T) {
	require.Empty(t, missed(t, http.MethodGet, "/nope").header.Get("Set-Cookie"))
}

// --- every method reaches the same answer on an unknown path ---

func TestRouteMiss_PostOnAnUnknownPath(t *testing.T) {
	r := missed(t, http.MethodPost, "/nope")
	require.Equal(t, http.StatusNotFound, r.status)
	require.Equal(t, notFoundBody, r.body)
}

func TestRouteMiss_PutOnAnUnknownPath(t *testing.T) {
	r := missed(t, http.MethodPut, "/nope")
	require.Equal(t, http.StatusNotFound, r.status)
	require.Equal(t, notFoundBody, r.body)
}

func TestRouteMiss_PatchOnAnUnknownPath(t *testing.T) {
	r := missed(t, http.MethodPatch, "/nope")
	require.Equal(t, http.StatusNotFound, r.status)
	require.Equal(t, notFoundBody, r.body)
}

func TestRouteMiss_DeleteOnAnUnknownPath(t *testing.T) {
	r := missed(t, http.MethodDelete, "/nope")
	require.Equal(t, http.StatusNotFound, r.status)
	require.Equal(t, notFoundBody, r.body)
}

func TestRouteMiss_HeadOnAnUnknownPath(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodHead, "/nope").status)
}

// --- unknown shapes of path ---

func TestRouteMiss_TheBareRootIsNotRouted(t *testing.T) {
	r := missed(t, http.MethodGet, "/")
	require.Equal(t, http.StatusNotFound, r.status)
	require.Equal(t, notFoundBody, r.body)
}

func TestRouteMiss_TheApiPrefixAloneIsNotRouted(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/api").status)
}

func TestRouteMiss_AnUnknownModulePrefixIsNotRouted(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/api/nothing").status)
}

func TestRouteMiss_APathBelowAnIdentifierRouteIsNotRouted(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/api/user/x/y").status)
}

func TestRouteMiss_ADeeplyNestedUnknownPathIsNotRouted(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/a/b/c/d/e").status)
}

func TestRouteMiss_AVeryLongUnknownPathIsNotRouted(t *testing.T) {
	long := "/"
	for i := 0; i < 200; i++ {
		long += "a"
	}
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, long).status)
}

func TestRouteMiss_RouteMatchingIsCaseSensitive(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/API/user").status)
}

func TestRouteMiss_TheSegmentNameIsCaseSensitive(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/api/User").status)
}

func TestRouteMiss_AQueryStringDoesNotRescueAnUnknownPath(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/nope?x=1").status)
}

func TestRouteMiss_EveryUnknownPathGivesTheIdenticalBody(t *testing.T) {
	server := newTestRouter(t)
	for _, p := range []string{"/nope", "/api", "/a/b/c", "/api/user/x/y"} {
		require.Equal(t, notFoundBody, do_(t, server, http.MethodGet, p, "", nil).body, p)
	}
}

// --- a wrong method on a known path is the same 404, never a 405 ---

func TestRouteMiss_GetOnTheLoginRouteIsNotFound(t *testing.T) {
	r := missed(t, http.MethodGet, "/api/auth/login")
	require.Equal(t, http.StatusNotFound, r.status)
	require.Equal(t, notFoundBody, r.body)
}

func TestRouteMiss_PutOnTheLoginRouteIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodPut, "/api/auth/login").status)
}

func TestRouteMiss_PatchOnTheLoginRouteIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodPatch, "/api/auth/login").status)
}

func TestRouteMiss_DeleteOnTheLoginRouteIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodDelete, "/api/auth/login").status)
}

func TestRouteMiss_GetOnTheRegisterRouteIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/api/auth/register").status)
}

func TestRouteMiss_PostOnTheUserListingIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodPost, "/api/user").status)
}

func TestRouteMiss_PatchOnTheUserListingIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodPatch, "/api/user").status)
}

func TestRouteMiss_DeleteOnTheUserListingIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodDelete, "/api/user").status)
}

func TestRouteMiss_PostOnTheCurrentUserRouteIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodPost, "/api/user/me").status)
}

// PUT and DELETE are registered on the identifier route, so the literal
// segment "me" is swallowed by the parameter and the request reaches the
// guard instead of the miss handler.
func TestRouteMiss_PutOnTheCurrentUserRouteIsSwallowedByTheIdentifierRoute(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, missed(t, http.MethodPut, "/api/user/me").status)
}

func TestRouteMiss_DeleteOnTheCurrentUserRouteIsSwallowedTheSameWay(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, missed(t, http.MethodDelete, "/api/user/me").status)
}

func TestRouteMiss_GetOnAnIdentifierRouteIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/api/user/"+seededUserID).status)
}

func TestRouteMiss_PatchOnAnIdentifierRouteIsNotFound(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodPatch, "/api/user/"+seededUserID).status)
}

func TestRouteMiss_AWrongMethodCarriesNoAllowHeader(t *testing.T) {
	require.Empty(t, missed(t, http.MethodGet, "/api/auth/login").header.Get("Allow"))
}

func TestRouteMiss_AWrongMethodKeepsThePlainTextMediaType(t *testing.T) {
	require.Equal(t, "text/plain", missed(t, http.MethodGet, "/api/auth/login").header.Get("Content-Type"))
}

func TestRouteMiss_AWrongMethodKeepsTheCrossOriginHeaders(t *testing.T) {
	requireCORS(t, missed(t, http.MethodGet, "/api/auth/login").header)
}

func TestRouteMiss_AWrongMethodNeverReachesTheHandler(t *testing.T) {
	require.NotContains(t, missed(t, http.MethodGet, "/api/auth/login").body, "status")
}

// --- the guarded routes answer the wrong method before the guard runs ---

func TestRouteMiss_AWrongMethodOnAGuardedRouteIsNotAnAuthFailure(t *testing.T) {
	r := missed(t, http.MethodPost, "/api/user/me")
	require.Equal(t, http.StatusNotFound, r.status)
	require.NotEqual(t, http.StatusUnauthorized, r.status)
}

func TestRouteMiss_AWrongMethodOnAGuardedRouteCarriesNoJSONBody(t *testing.T) {
	require.Equal(t, notFoundBody, missed(t, http.MethodPost, "/api/user/me").body)
}

func TestRouteMiss_TheLogoutRouteRejectsOtherMethods(t *testing.T) {
	require.Equal(t, http.StatusNotFound, missed(t, http.MethodGet, "/api/auth/logout").status)
}

// The static mount is a wildcard route, so the bare prefix is one trailing
// slash away from matching and is redirected rather than missed.
func TestRouteMiss_TheBareAssetsPrefixIsRedirectedNotMissed(t *testing.T) {
	r := missed(t, http.MethodGet, "/assets")
	require.Equal(t, http.StatusMovedPermanently, r.status)
	require.Equal(t, "/assets/", r.header.Get("Location"))
}
