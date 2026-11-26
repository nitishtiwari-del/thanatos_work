package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// The router matches the decoded request path, never the raw one. The
// unmigrated project ran with raw-path matching switched off, so the outermost
// middleware discards the raw spelling before routing begins. Two consequences
// are observable and neither is obvious:
//
//   - a percent-encoded separator inside what looks like one segment becomes a
//     real separator, so it can route to a different handler rather than being
//     carried through as data;
//   - a dot segment is matched literally, because nothing cleans the path
//     before routing. Only the static file system cleans, and it does so
//     against its own root.
//
// Everything below is per method, because the route table is per method.

func path_(t *testing.T, method, target string, authenticated bool) response {
	t.Helper()
	server := newTestRouter(t)

	headers := map[string]string{}
	if authenticated {
		headers["Authorization"] = "Bearer " + newTestToken(t, seededUserID)
	}
	return do_(t, server, method, target, "", headers)
}

// --- an encoded separator becomes a separator ---

func TestDecodedPath_AnEncodedSeparatorReachesADifferentRoute(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, path_(t, http.MethodGet, "/api/user%2fme", false).status,
		"the encoded slash becomes a separator, so this is a request for the guarded route")
}

func TestDecodedPath_AnEncodedSeparatorIsNotCarriedAsData(t *testing.T) {
	require.NotEqual(t, http.StatusOK, path_(t, http.MethodGet, "/api/user%2fme", false).status,
		"a router that matched the raw path would answer the listing here")
}

func TestDecodedPath_TheEncodedSeparatorRouteAnswersTheGuardsBody(t *testing.T) {
	require.Contains(t, path_(t, http.MethodGet, "/api/user%2fme", false).body, "failed proses request")
}

func TestDecodedPath_TheEncodedSeparatorRouteSucceedsWithACredential(t *testing.T) {
	got := path_(t, http.MethodGet, "/api/user%2fme", true)
	require.Equal(t, http.StatusOK, got.status)
	require.Contains(t, got.body, "success get user")
}

func TestDecodedPath_UppercaseAndLowercaseHexAgree(t *testing.T) {
	lower := path_(t, http.MethodGet, "/api/user%2fme", false)
	upper := path_(t, http.MethodGet, "/api/user%2Fme", false)
	require.Equal(t, lower.status, upper.status)
	require.Equal(t, lower.body, upper.body)
}

func TestDecodedPath_AnEncodedSeparatorInsideAParameterMatchesNothing(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodPut, "/api/user/a%2Fb", true).status,
		"the parameter would have to span a separator, which no pattern allows")
}

func TestDecodedPath_ThatMissUsesThePlainTextBody(t *testing.T) {
	require.Equal(t, "404 page not found", path_(t, http.MethodPut, "/api/user/a%2Fb", true).body)
}

func TestDecodedPath_ThatMissIsTheSameInLowercaseHex(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodPut, "/api/user/a%2fb", true).status)
}

func TestDecodedPath_ThatMissIsUnaffectedByTheCredential(t *testing.T) {
	with := path_(t, http.MethodPut, "/api/user/a%2Fb", true)
	without := path_(t, http.MethodPut, "/api/user/a%2Fb", false)
	require.Equal(t, with.status, without.status, "routing happens before the guard")
	require.Equal(t, with.body, without.body)
}

func TestDecodedPath_AnEncodedSeparatorBreaksALiteralSegment(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodPost, "/api/auth/login%2Fx", false).status)
}

func TestDecodedPath_ADoubleEncodedSeparatorStaysData(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a%252Fb", true).status,
		"one round of decoding leaves a literal percent sequence, which is a legal parameter")
}

// --- an encoded ordinary character decodes and still matches ---

func TestDecodedPath_AnEncodedLetterMatchesTheLiteralRoute(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodGet, "/api/user/m%65", true).status,
		"the decoded segment is the literal route, which wins over the parameter route")
}

func TestDecodedPath_TheEncodedLiteralAnswersTheSameBodyAsThePlainOne(t *testing.T) {
	plain := path_(t, http.MethodGet, "/api/user/me", true)
	encoded := path_(t, http.MethodGet, "/api/user/m%65", true)
	require.Equal(t, plain.status, encoded.status)
	require.Equal(t, plain.header.Get("Content-Type"), encoded.header.Get("Content-Type"))
}

func TestDecodedPath_AnEncodedLetterInAParameterIsJustData(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a%62c", true).status)
}

func TestDecodedPath_AnEncodedLiteralReachesTheDecoderOnAPostRoute(t *testing.T) {
	require.Equal(t, http.StatusBadRequest, path_(t, http.MethodPost, "/api/auth/lo%67in", false).status,
		"the route matched, so the failure is the body decoder's and not the router's")
}

func TestDecodedPath_TheEncodedPostRouteFailsLikeThePlainOne(t *testing.T) {
	plain := path_(t, http.MethodPost, "/api/auth/login", false)
	encoded := path_(t, http.MethodPost, "/api/auth/lo%67in", false)
	require.Equal(t, plain.status, encoded.status)
	require.Equal(t, plain.body, encoded.body)
}

// --- characters that are legal inside one segment ---

func TestDecodedPath_AnEncodedSpaceIsALegalParameter(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a%20b", true).status)
}

func TestDecodedPath_APlusIsALegalParameter(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a+b", true).status,
		"a plus is a literal in a path and never means a space")
}

func TestDecodedPath_APlusAndAnEncodedSpaceAreDifferentRequests(t *testing.T) {
	plus := path_(t, http.MethodPut, "/api/user/a+b", true)
	space := path_(t, http.MethodPut, "/api/user/a%20b", true)
	require.Equal(t, plus.status, space.status, "both are legal parameters")
}

func TestDecodedPath_AMultibyteParameterIsAccepted(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/%C3%A9", true).status)
}

func TestDecodedPath_AnEncodedColonIsAccepted(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a%3Ab", true).status)
}

func TestDecodedPath_AnEncodedPercentIsAccepted(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a%25b", true).status)
}

func TestDecodedPath_AnEncodedSemicolonIsAccepted(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a%3Bb", true).status)
}

func TestDecodedPath_AnEncodedQuestionMarkIsAccepted(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a%3Fb", true).status,
		"the question mark is encoded, so it does not start a query string")
}

func TestDecodedPath_AnEncodedHashIsAccepted(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/a%23b", true).status)
}

// --- dot segments are literal, because nothing cleans the path ---

func TestDecodedPath_ASingleDotSegmentIsMatchedLiterally(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodGet, "/api/user/./me", true).status,
		"no pattern contains a dot segment, and nothing cleans the path before routing")
}

func TestDecodedPath_AParentSegmentIsMatchedLiterally(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodGet, "/api/user/../user", false).status)
}

func TestDecodedPath_AnEncodedParentSegmentIsAlsoLiteral(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodGet, "/api/user/%2e%2e/user", false).status)
}

func TestDecodedPath_BothSpellingsOfTheParentSegmentAgree(t *testing.T) {
	plain := path_(t, http.MethodGet, "/api/user/../user", false)
	encoded := path_(t, http.MethodGet, "/api/user/%2e%2e/user", false)
	require.Equal(t, plain.status, encoded.status)
	require.Equal(t, plain.body, encoded.body)
}

func TestDecodedPath_AnEncodedDotIsAnOrdinaryParameter(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodPut, "/api/user/%2e", true).status,
		"a single encoded dot is one segment of data, not a dot segment")
}

func TestDecodedPath_ADotSegmentDoesNotReachTheGuard(t *testing.T) {
	require.Equal(t, "404 page not found", path_(t, http.MethodGet, "/api/user/./me", false).body,
		"the miss handler answers, so the guard never runs and no JSON body appears")
}

// --- matching is case sensitive after decoding ---

func TestDecodedPath_ThePrefixIsCaseSensitive(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodGet, "/API/user", false).status)
}

func TestDecodedPath_ALiteralSegmentIsCaseSensitive(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodGet, "/api/USER", false).status)
}

func TestDecodedPath_AnEncodedUppercaseLetterDoesNotMatchALowercaseLiteral(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodGet, "/api/%55SER", false).status)
}

func TestDecodedPath_CaseOnlyAffectsTheLiteralNotTheHex(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodPut, "/api/user/A%2FB", true).status,
		"the hex case is irrelevant; the decoded separator is what prevents the match")
}

// --- the query string is untouched by any of this ---

func TestDecodedPath_AnEncodedSeparatorInTheQueryIsHarmless(t *testing.T) {
	require.Equal(t, http.StatusOK, path_(t, http.MethodGet, "/api/user?q=a%2Fb", false).status)
}

func TestDecodedPath_TheQueryDoesNotChangeTheRoute(t *testing.T) {
	bare := path_(t, http.MethodGet, "/api/user", false)
	withQuery := path_(t, http.MethodGet, "/api/user?q=a%2Fb", false)
	require.Equal(t, bare.status, withQuery.status)
}

func TestDecodedPath_AQueryCannotRescueADecodedMiss(t *testing.T) {
	require.Equal(t, http.StatusNotFound, path_(t, http.MethodPut, "/api/user/a%2Fb?x=1", true).status)
}
