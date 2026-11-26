package tests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The router surface below is not produced by any handler in this repository.
// It is produced by the HTTP layer itself: the 404 body, the absence of a 405,
// the trailing-slash redirects, the static handler's bodiless 404 and the
// preflight short-circuit. Those bytes are the part of the public interface a
// framework migration is most likely to lose, so they are asserted directly.

func TestRouter_UnknownRouteServesPlainTextNotFound(t *testing.T) {
	server := newTestRouter(t)

	res := do_(t, server, http.MethodGet, "/nope", "", nil)

	assert.Equal(t, http.StatusNotFound, res.status)
	assert.Equal(t, "text/plain", res.header.Get("Content-Type"))
	assert.Equal(t, "404 page not found", res.body)
	requireCORS(t, res.header)
}

func TestRouter_UnknownMethodIsNotFoundNotMethodNotAllowed(t *testing.T) {
	server := newTestRouter(t)

	for _, method := range []string{http.MethodDelete, http.MethodPost, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			res := do_(t, server, method, "/api/user", "", nil)

			assert.Equal(t, http.StatusNotFound, res.status)
			assert.Equal(t, "text/plain", res.header.Get("Content-Type"))
			assert.Equal(t, "404 page not found", res.body)
			assert.Empty(t, res.header.Get("Allow"))
		})
	}
}

func TestRouter_TrailingSlashRedirects(t *testing.T) {
	server := newTestRouter(t)

	tests := []struct {
		name     string
		method   string
		target   string
		status   int
		location string
	}{
		{"strip slash on GET", http.MethodGet, "/api/user/", http.StatusMovedPermanently, "/api/user"},
		{"add slash on GET", http.MethodGet, "/assets", http.StatusMovedPermanently, "/assets/"},
		{"non GET uses 307", http.MethodPost, "/api/auth/login/", http.StatusTemporaryRedirect, "/api/auth/login"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := do_(t, server, tc.method, tc.target, "", nil)

			assert.Equal(t, tc.status, res.status)
			assert.Equal(t, tc.location, res.header.Get("Location"))
			// The redirect is decided before the middleware chain runs, so it
			// carries no CORS headers.
			requireNoCORS(t, res.header)
		})
	}
}

func TestRouter_RedirectIsMethodAware(t *testing.T) {
	server := newTestRouter(t)

	t.Run("PUT on the collection path is not redirected", func(t *testing.T) {
		res := do_(t, server, http.MethodPut, "/api/user/", "", nil)

		assert.Equal(t, http.StatusNotFound, res.status)
		assert.Equal(t, "404 page not found", res.body)
		assert.Empty(t, res.header.Get("Location"))
	})

	t.Run("OPTIONS is answered by CORS rather than redirected", func(t *testing.T) {
		res := do_(t, server, http.MethodOptions, "/api/user/", "", nil)

		assert.Equal(t, http.StatusNoContent, res.status)
		assert.Empty(t, res.header.Get("Location"))
		requireCORS(t, res.header)
	})
}

func TestRouter_RedirectHonoursForwardedPrefix(t *testing.T) {
	server := newTestRouter(t)

	tests := []struct {
		name     string
		prefix   string
		location string
	}{
		{"unsafe characters are stripped", "/a$b!c*d", "/abcd/api/user"},
		{"repeated separators collapse", "//x//y", "/x/y/api/user"},
		{"a dot prefix is ignored", ".", "/api/user"},
		{"a trailing separator is cleaned", "/trail/", "/trail/api/user"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := do_(t, server, http.MethodGet, "/api/user/", "", map[string]string{
				"X-Forwarded-Prefix": tc.prefix,
			})

			assert.Equal(t, http.StatusMovedPermanently, res.status)
			assert.Equal(t, tc.location, res.header.Get("Location"))
		})
	}
}

func TestRouter_PreflightIsAnsweredWithoutABody(t *testing.T) {
	server := newTestRouter(t)

	for _, target := range []string{"/api/auth/login", "/api/user", "/nope"} {
		t.Run(target, func(t *testing.T) {
			res := do_(t, server, http.MethodOptions, target, "", map[string]string{
				"Origin":                        "http://example.com",
				"Access-Control-Request-Method": http.MethodPost,
			})

			assert.Equal(t, http.StatusNoContent, res.status)
			assert.Empty(t, res.body)
			assert.Empty(t, res.header.Get("Content-Type"))
			requireCORS(t, res.header)
		})
	}
}

func TestRouter_StaticMissingFileIsABodilessNotFound(t *testing.T) {
	server := newTestRouter(t)

	for _, target := range []string{"/assets/nothing.txt", "/assets/", "/assets//nothing.txt"} {
		t.Run(target, func(t *testing.T) {
			res := do_(t, server, http.MethodGet, target, "", nil)

			assert.Equal(t, http.StatusNotFound, res.status)
			assert.Empty(t, res.body)
			// The static handler commits the status before it knows whether the
			// file exists, so no Content-Type is ever negotiated.
			assert.Empty(t, res.header.Get("Content-Type"))
			requireCORS(t, res.header)
		})
	}
}

func TestRouter_PathsAreMatchedAfterPercentDecoding(t *testing.T) {
	server := newTestRouter(t)

	tests := []struct {
		name   string
		method string
		target string
	}{
		{"an encoded separator does not stay inside a parameter", http.MethodPut, "/api/user/a%2Fb"},
		{"an encoded path segment does not match a literal", http.MethodPost, "/api/auth/login%2Fx"},
		{"encoded dot segments do not match", http.MethodGet, "/api/user/%2e%2e/user"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := do_(t, server, tc.method, tc.target, "", nil)

			assert.Equal(t, http.StatusNotFound, res.status)
			assert.Equal(t, "404 page not found", res.body)
		})
	}
}

func TestRouter_RoutingIsLiteralAndCaseSensitive(t *testing.T) {
	server := newTestRouter(t)

	for _, target := range []string{"//api/user", "/api//user", "/api/user/me//", "/API/user", "/api/user/ME", "/api", "/api/"} {
		t.Run(target, func(t *testing.T) {
			res := do_(t, server, http.MethodGet, target, "", nil)

			assert.Equal(t, http.StatusNotFound, res.status)
			assert.Equal(t, "404 page not found", res.body)
		})
	}
}

func TestRouter_GuardRejectsEveryMalformedCredential(t *testing.T) {
	server := newTestRouter(t)

	tests := []struct {
		name   string
		header string
		body   string
	}{
		{"no header at all", "", `{"status":false,"message":"failed proses request","error":"token not found"}`},
		{"a scheme the guard does not recognise", "Basic abcdef", `{"status":false,"message":"failed proses request","error":"token not valid"}`},
		{"a bearer token that does not parse", "Bearer not-a-token", `{"status":false,"message":"failed proses request","error":"token not valid"}`},
		{"a bearer prefix that is not at the start", "xxBearer not-a-token", `{"status":false,"message":"failed proses request","error":"token not valid"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			headers := map[string]string{}
			if tc.header != "" {
				headers["Authorization"] = tc.header
			}

			res := do_(t, server, http.MethodGet, "/api/user/me", "", headers)

			assert.Equal(t, http.StatusUnauthorized, res.status)
			assert.Equal(t, "application/json; charset=utf-8", res.header.Get("Content-Type"))
			assert.Equal(t, tc.body, res.body)
			requireCORS(t, res.header)
		})
	}
}

func TestRouter_GuardedRoutesAllRequireACredential(t *testing.T) {
	server := newTestRouter(t)

	tests := []struct {
		method string
		target string
	}{
		{http.MethodGet, "/api/user/me"},
		{http.MethodPut, "/api/user/" + seededUserID},
		{http.MethodDelete, "/api/user/" + seededUserID},
	}

	for _, tc := range tests {
		t.Run(tc.method+" "+tc.target, func(t *testing.T) {
			res := do_(t, server, tc.method, tc.target, "", nil)
			assert.Equal(t, http.StatusUnauthorized, res.status)
		})
	}
}

func TestRouter_ListingIsPublicAndPaginated(t *testing.T) {
	server := newTestRouter(t)

	res := do_(t, server, http.MethodGet, "/api/user", "", nil)

	require.Equal(t, http.StatusOK, res.status)
	assert.Equal(t, "application/json; charset=utf-8", res.header.Get("Content-Type"))
	assert.Contains(t, res.body, `"message":"success get list user"`)
	assert.Contains(t, res.body, `"pagination":{"page":1,"per_page":10,"max_page":1,"total":2}`)
	// "id asc" is the default sort, so the smaller identifier comes first.
	assert.Less(t, indexOf(res.body, seededUserID), indexOf(res.body, seededAdminID))
	// A JSON body is marshalled, not encoded, so it carries no trailing newline.
	assert.False(t, len(res.body) > 0 && res.body[len(res.body)-1] == '\n')
}

func TestRouter_ListingCarriesTheInheritedPaginationOddities(t *testing.T) {
	server := newTestRouter(t)

	t.Run("per_page is not clamped because the query rebind overwrites it", func(t *testing.T) {
		res := do_(t, server, http.MethodGet, "/api/user?per_page=1000", "", nil)

		require.Equal(t, http.StatusOK, res.status)
		assert.Contains(t, res.body, `"per_page":1000`)
	})

	t.Run("search filters the rows but not the total", func(t *testing.T) {
		res := do_(t, server, http.MethodGet, "/api/user?search=nothingmatches", "", nil)

		require.Equal(t, http.StatusOK, res.status)
		assert.Contains(t, res.body, `"data":[]`)
		assert.Contains(t, res.body, `"total":2`)
	})

	t.Run("a page beyond the end is still a success", func(t *testing.T) {
		res := do_(t, server, http.MethodGet, "/api/user?page=99", "", nil)

		require.Equal(t, http.StatusOK, res.status)
		assert.Contains(t, res.body, `"page":99`)
	})
}

func TestRouter_MeReturnsTheTokenSubject(t *testing.T) {
	server := newTestRouter(t)

	res := do_(t, server, http.MethodGet, "/api/user/me", "", map[string]string{
		"Authorization": "Bearer " + newTestToken(t, seededUserID),
	})

	require.Equal(t, http.StatusOK, res.status)
	assert.Contains(t, res.body, `"message":"success get user"`)
	assert.Contains(t, res.body, seededUserID)
	assert.Contains(t, res.body, "user1234@gmail.com")
}

func TestRouter_UpdateIgnoresThePathIdentifier(t *testing.T) {
	server := newTestRouter(t)
	token := "Bearer " + newTestToken(t, seededUserID)

	// The handler never reads the {id} parameter: it updates the subject of the
	// token. Addressing another user's identifier therefore still updates the
	// caller, which is the behaviour the original router had.
	res := do_(t, server, http.MethodPut, "/api/user/"+seededAdminID, `{"name":"renamed"}`, map[string]string{
		"Authorization": token,
		"Content-Type":  "application/json",
	})

	require.Equal(t, http.StatusOK, res.status)
	assert.Contains(t, res.body, `"name":"renamed"`)

	me := do_(t, server, http.MethodGet, "/api/user/me", "", map[string]string{"Authorization": token})
	require.Equal(t, http.StatusOK, me.status)
	assert.Contains(t, me.body, `"name":"renamed"`)
}

func TestRouter_UpdateRejectsAMalformedBody(t *testing.T) {
	server := newTestRouter(t)

	res := do_(t, server, http.MethodPut, "/api/user/"+seededUserID, `{`, map[string]string{
		"Authorization": "Bearer " + newTestToken(t, seededUserID),
		"Content-Type":  "application/json",
	})

	assert.Equal(t, http.StatusBadRequest, res.status)
	assert.Contains(t, res.body, `"message":"failed get data from body"`)
	assert.Contains(t, res.body, `"error":"unexpected EOF"`)
}

func TestRouter_DeleteRemovesTheCaller(t *testing.T) {
	server := newTestRouter(t)
	token := "Bearer " + newTestToken(t, seededUserID)

	res := do_(t, server, http.MethodDelete, "/api/user/"+seededUserID, "", map[string]string{
		"Authorization": token,
	})

	require.Equal(t, http.StatusOK, res.status)
	assert.Contains(t, res.body, `"message":"success delete user"`)

	after := do_(t, server, http.MethodGet, "/api/user/me", "", map[string]string{"Authorization": token})
	assert.Equal(t, http.StatusBadRequest, after.status)
}

func TestRouter_HeadIsOnlyServedWhereItWasRegistered(t *testing.T) {
	server := newTestRouter(t)

	t.Run("the static tree answers HEAD", func(t *testing.T) {
		res := do_(t, server, http.MethodHead, "/assets/nothing.txt", "", nil)
		assert.Equal(t, http.StatusNotFound, res.status)
		assert.Empty(t, res.header.Get("Content-Type"))
	})

	t.Run("an API route registered for GET does not answer HEAD", func(t *testing.T) {
		res := do_(t, server, http.MethodHead, "/api/user", "", nil)
		assert.Equal(t, http.StatusNotFound, res.status)
	})
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
