package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// The previous framework redirected a near-miss path to its registered
// neighbour, in both directions, choosing the status from the method and
// issuing the response before any middleware ran -- which is why these are the
// only responses in the application that carry no cross-origin headers.

func redirected(t *testing.T, method, target string, headers map[string]string) response {
	t.Helper()
	return do_(t, newTestRouter(t), method, target, "", headers)
}

// --- a GET near-miss is a permanent redirect ---

func TestSlashRedirect_GetAddsTheMissingSlashAsPermanent(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/", nil)
	require.Equal(t, http.StatusMovedPermanently, r.status)
	require.Equal(t, "/api/user", r.header.Get("Location"))
}

func TestSlashRedirect_GetPermanentCarriesTheHTMLBody(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/", nil)
	require.Equal(t, "<a href=\"/api/user\">Moved Permanently</a>.\n\n", r.body)
}

func TestSlashRedirect_GetPermanentDeclaresHTML(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/", nil)
	require.Equal(t, "text/html; charset=utf-8", r.header.Get("Content-Type"))
}

func TestSlashRedirect_GetOnTheCurrentUserRouteIsPermanent(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", nil)
	require.Equal(t, http.StatusMovedPermanently, r.status)
	require.Equal(t, "/api/user/me", r.header.Get("Location"))
}

// HEAD is not a registered method on the current-user route, so that method's
// own tree has nothing to redirect to and the request is missed instead.
func TestSlashRedirect_HeadIsNotRedirectedWhereOnlyGetIsRegistered(t *testing.T) {
	r := redirected(t, http.MethodHead, "/api/user/me/", nil)
	require.Equal(t, http.StatusNotFound, r.status)
}

// --- every other method is a temporary redirect ---

func TestSlashRedirect_PostStripsTheSlashAsTemporary(t *testing.T) {
	r := redirected(t, http.MethodPost, "/api/auth/login/", nil)
	require.Equal(t, http.StatusTemporaryRedirect, r.status)
	require.Equal(t, "/api/auth/login", r.header.Get("Location"))
}

func TestSlashRedirect_PostOnRegisterIsTemporary(t *testing.T) {
	r := redirected(t, http.MethodPost, "/api/auth/register/", nil)
	require.Equal(t, http.StatusTemporaryRedirect, r.status)
	require.Equal(t, "/api/auth/register", r.header.Get("Location"))
}

func TestSlashRedirect_PostOnLogoutIsTemporary(t *testing.T) {
	r := redirected(t, http.MethodPost, "/api/auth/logout/", nil)
	require.Equal(t, http.StatusTemporaryRedirect, r.status)
}

func TestSlashRedirect_PutIsTemporary(t *testing.T) {
	r := redirected(t, http.MethodPut, "/api/user/abc/", nil)
	require.Equal(t, http.StatusTemporaryRedirect, r.status)
	require.Equal(t, "/api/user/abc", r.header.Get("Location"))
}

func TestSlashRedirect_DeleteIsTemporary(t *testing.T) {
	r := redirected(t, http.MethodDelete, "/api/user/abc/", nil)
	require.Equal(t, http.StatusTemporaryRedirect, r.status)
}

// --- the temporary redirect carries nothing but its target ---

func TestSlashRedirect_TemporaryCarriesAnEmptyBody(t *testing.T) {
	require.Empty(t, redirected(t, http.MethodPost, "/api/auth/login/", nil).body)
}

func TestSlashRedirect_TemporaryDeclaresNoMediaType(t *testing.T) {
	require.Empty(t, redirected(t, http.MethodPost, "/api/auth/login/", nil).header.Get("Content-Type"))
}

func TestSlashRedirect_TemporaryAndPermanentDisagreeOnTheBody(t *testing.T) {
	permanent := redirected(t, http.MethodGet, "/api/user/", nil)
	temporary := redirected(t, http.MethodPost, "/api/auth/login/", nil)
	require.NotEmpty(t, permanent.body)
	require.Empty(t, temporary.body)
}

// --- the redirect is issued ahead of the middleware chain ---

func TestSlashRedirect_PermanentCarriesNoCrossOriginHeaders(t *testing.T) {
	requireNoCORS(t, redirected(t, http.MethodGet, "/api/user/", nil).header)
}

func TestSlashRedirect_TemporaryCarriesNoCrossOriginHeaders(t *testing.T) {
	requireNoCORS(t, redirected(t, http.MethodPost, "/api/auth/login/", nil).header)
}

func TestSlashRedirect_ARedirectOnAGuardedRouteSkipsTheGuard(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", nil)
	require.Equal(t, http.StatusMovedPermanently, r.status)
	require.NotEqual(t, http.StatusUnauthorized, r.status)
}

func TestSlashRedirect_ARedirectOnAGuardedRouteCarriesNoJSONBody(t *testing.T) {
	require.NotContains(t, redirected(t, http.MethodGet, "/api/user/me/", nil).body, "failed proses request")
}

// --- the decision is taken per method, against that method's own routes ---

func TestSlashRedirect_OptionsOnATrailingSlashIsAnsweredByTheCORSLayer(t *testing.T) {
	r := redirected(t, http.MethodOptions, "/api/user/", nil)
	require.Equal(t, http.StatusNoContent, r.status)
}

func TestSlashRedirect_PutOnTheListingTrailingSlashIsNotRedirected(t *testing.T) {
	r := redirected(t, http.MethodPut, "/api/user/", nil)
	require.NotEqual(t, http.StatusTemporaryRedirect, r.status)
}

func TestSlashRedirect_PatchIsNeverRedirectedBecauseNoPatchRouteExists(t *testing.T) {
	r := redirected(t, http.MethodPatch, "/api/user/", nil)
	require.Equal(t, http.StatusNotFound, r.status)
}

func TestSlashRedirect_TheRootIsNeverRedirected(t *testing.T) {
	require.Equal(t, http.StatusNotFound, redirected(t, http.MethodGet, "/", nil).status)
}

func TestSlashRedirect_AnUnknownPathIsNotRedirected(t *testing.T) {
	require.Equal(t, http.StatusNotFound, redirected(t, http.MethodGet, "/nope/", nil).status)
}

func TestSlashRedirect_AnUnknownPathWithoutASlashIsNotRedirected(t *testing.T) {
	require.Equal(t, http.StatusNotFound, redirected(t, http.MethodGet, "/nope", nil).status)
}

func TestSlashRedirect_AMatchedPathIsNotRedirected(t *testing.T) {
	require.Equal(t, http.StatusOK, redirected(t, http.MethodGet, "/api/user", nil).status)
}

// --- the forwarded prefix is sanitised, then prepended ---

func TestSlashRedirect_AForwardedPrefixIsPrependedToTheTarget(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", map[string]string{"X-Forwarded-Prefix": "/gw"})
	require.Equal(t, "/gw/api/user/me", r.header.Get("Location"))
}

func TestSlashRedirect_AForwardedPrefixAppearsInTheBodyToo(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", map[string]string{"X-Forwarded-Prefix": "/gw"})
	require.Equal(t, "<a href=\"/gw/api/user/me\">Moved Permanently</a>.\n\n", r.body)
}

func TestSlashRedirect_RepeatedSlashesInTheForwardedPrefixCollapse(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", map[string]string{"X-Forwarded-Prefix": "//gw//"})
	require.Equal(t, "/gw/api/user/me", r.header.Get("Location"))
}

func TestSlashRedirect_DotSegmentsInTheForwardedPrefixAreResolved(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", map[string]string{"X-Forwarded-Prefix": "/a/../b"})
	require.Equal(t, "/b/api/user/me", r.header.Get("Location"))
}

func TestSlashRedirect_DisallowedCharactersAreDroppedFromTheForwardedPrefix(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", map[string]string{"X-Forwarded-Prefix": "/g w!@#"})
	require.Equal(t, "/gw/api/user/me", r.header.Get("Location"))
}

func TestSlashRedirect_DigitsAndHyphensSurviveTheForwardedPrefix(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", map[string]string{"X-Forwarded-Prefix": "/v1-2"})
	require.Equal(t, "/v1-2/api/user/me", r.header.Get("Location"))
}

func TestSlashRedirect_AnEmptyForwardedPrefixIsIgnored(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/me/", map[string]string{"X-Forwarded-Prefix": ""})
	require.Equal(t, "/api/user/me", r.header.Get("Location"))
}

func TestSlashRedirect_AForwardedPrefixAppliesToTheTemporaryRedirectToo(t *testing.T) {
	r := redirected(t, http.MethodPost, "/api/auth/login/", map[string]string{"X-Forwarded-Prefix": "/gw"})
	require.Equal(t, "/gw/api/auth/login", r.header.Get("Location"))
}

func TestSlashRedirect_AForwardedPrefixDoesNotChangeTheStatus(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/", map[string]string{"X-Forwarded-Prefix": "/gw"})
	require.Equal(t, http.StatusMovedPermanently, r.status)
}

func TestSlashRedirect_AForwardedPrefixOnAMatchedPathChangesNothing(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user", map[string]string{"X-Forwarded-Prefix": "/gw"})
	require.Equal(t, http.StatusOK, r.status)
	require.Empty(t, r.header.Get("Location"))
}

// --- the target is a path, never an absolute URL ---

func TestSlashRedirect_TheTargetIsRelative(t *testing.T) {
	require.NotContains(t, redirected(t, http.MethodGet, "/api/user/", nil).header.Get("Location"), "://")
}

func TestSlashRedirect_TheTargetStartsAtTheRoot(t *testing.T) {
	require.Equal(t, byte('/'), redirected(t, http.MethodGet, "/api/user/", nil).header.Get("Location")[0])
}

func TestSlashRedirect_TheQueryStringIsCarriedThrough(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/?page=2", nil)
	require.Equal(t, "/api/user?page=2", r.header.Get("Location"))
}

func TestSlashRedirect_TheQueryStringSurvivesAForwardedPrefix(t *testing.T) {
	r := redirected(t, http.MethodGet, "/api/user/?page=2", map[string]string{"X-Forwarded-Prefix": "/gw"})
	require.Equal(t, "/gw/api/user?page=2", r.header.Get("Location"))
}

func TestSlashRedirect_NoSessionCookieIsWrittenOnARedirect(t *testing.T) {
	require.Empty(t, redirected(t, http.MethodGet, "/api/user/", nil).header.Get("Set-Cookie"))
}

func TestSlashRedirect_TheStaticMountRedirectsItsBarePrefix(t *testing.T) {
	r := redirected(t, http.MethodGet, "/assets", nil)
	require.Equal(t, http.StatusMovedPermanently, r.status)
	require.Equal(t, "/assets/", r.header.Get("Location"))
}

// The permanent status is reserved for GET; the static mount registers HEAD
// as well, so the same near-miss is a temporary redirect under HEAD.
func TestSlashRedirect_TheStaticMountHeadRedirectIsTemporary(t *testing.T) {
	r := redirected(t, http.MethodHead, "/assets", nil)
	require.Equal(t, http.StatusTemporaryRedirect, r.status)
	require.Equal(t, "/assets/", r.header.Get("Location"))
}
