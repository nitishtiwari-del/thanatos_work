package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/httpx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pkg/httpx carries the pieces of the response the previous framework used to
// supply. Each one is observable over the wire, so each one is pinned here.

func TestHTTPX_JSONWritesMarshalledBytesWithoutATrailingNewline(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.JSON(rec, http.StatusCreated, map[string]any{"a": 1})

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))
	assert.Equal(t, `{"a":1}`, rec.Body.String())
}

func TestHTTPX_JSONDoesNotOverrideAContentTypeAlreadyChosen(t *testing.T) {
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "application/problem+json")

	httpx.JSON(rec, http.StatusBadRequest, map[string]any{"a": 1})

	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
}

func TestHTTPX_JSONOmitsTheBodyForStatusesThatCannotCarryOne(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.JSON(rec, http.StatusNoContent, map[string]any{"a": 1})

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
}

func TestHTTPX_StatusWritesNoBodyAndNoContentType(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.Status(rec, http.StatusNoContent)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.Empty(t, rec.Header().Get("Content-Type"))
}

func TestHTTPX_NotFoundUsesUnadornedTextPlain(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.NotFound(rec, httptest.NewRequest(http.MethodGet, "/missing", nil))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	// Neither a charset parameter nor the sniffing opt-out the standard
	// library's own NotFound handler adds.
	assert.Equal(t, "text/plain", rec.Header().Get("Content-Type"))
	assert.Empty(t, rec.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "404 page not found", rec.Body.String())
}

func TestHTTPX_NotFoundLeavesAnAlreadyWrittenResponseAlone(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/missing", nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusTeapot, map[string]any{"already": true})
		httpx.NotFound(w, r)
	})
	httpx.Recover(handler).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusTeapot, rec.Code)
	assert.Equal(t, `{"already":true}`, rec.Body.String())
}

func TestHTTPX_RecoverTurnsAPanicIntoABodilessInternalServerError(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)

	handler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	httpx.Recover(handler).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.Empty(t, rec.Header().Get("Content-Type"))
}

func TestHTTPX_RecoverLeavesASuccessfulResponseUntouched(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
	})
	httpx.Recover(handler).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, `{"ok":true}`, rec.Body.String())
}

func TestHTTPX_TheWriterDefersTheStatusSoALaterHandlerCanReplaceIt(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/deferred", nil)

	// This is what lets the static handler commit a 404 before it knows
	// whether the file exists and still serve the file with a 200.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		httpx.JSON(w, http.StatusOK, map[string]any{"served": true})
	})
	httpx.Recover(handler).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, `{"served":true}`, rec.Body.String())
}

func TestHTTPX_RequestValuesRoundTrip(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	req = httpx.Set(req, httpx.ContextKeyUserID, "abc")
	req = httpx.Set(req, httpx.ContextKeyToken, "tok")

	value, ok := httpx.Get(req, httpx.ContextKeyUserID)
	require.True(t, ok)
	assert.Equal(t, "abc", value)
	assert.Equal(t, "tok", httpx.MustGet(req, httpx.ContextKeyToken))
}

func TestHTTPX_MustGetPanicsForAValueTheGuardNeverSet(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	_, ok := httpx.Get(req, httpx.ContextKeyUserID)
	assert.False(t, ok)

	// An unguarded handler that reads the subject of the request panics, and
	// the recovery middleware turns that into the bodiless 500 asserted above.
	assert.Panics(t, func() {
		httpx.MustGet(req, httpx.ContextKeyUserID)
	})
}

func TestHTTPX_NewServerInstallsTheSameHandlerOnBothMissRoutes(t *testing.T) {
	server := httpx.NewServer()
	server.Get("/only-get", func(w http.ResponseWriter, r *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	t.Run("an unrouted path", func(t *testing.T) {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/absent", nil))

		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Equal(t, "404 page not found", rec.Body.String())
	})

	t.Run("a routed path reached with the wrong method", func(t *testing.T) {
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/only-get", nil))

		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Equal(t, "404 page not found", rec.Body.String())
		assert.Empty(t, rec.Header().Get("Allow"))
	})
}

func TestHTTPX_DirRefusesToEnumerateADirectory(t *testing.T) {
	listing := httpx.Dir(".", true)
	_, isOnlyFiles := listing.(*httpx.OnlyFilesFS)
	assert.False(t, isOnlyFiles)

	hidden := httpx.Dir(".", false)
	only, isOnlyFiles := hidden.(*httpx.OnlyFilesFS)
	require.True(t, isOnlyFiles)

	f, err := only.Open("/")
	require.NoError(t, err)
	defer f.Close()

	entries, err := f.Readdir(-1)
	require.NoError(t, err)
	assert.Empty(t, entries)
}
