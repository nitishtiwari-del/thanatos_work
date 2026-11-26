package response

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/types"
	"github.com/gin-gonic/gin"
)

// newTestContext builds a gin context around a response recorder. Requests that
// carry a body are sent as JSON, like the clients of the API do.
func newTestContext(method, target string, body io.Reader) (*gin.Context, *httptest.ResponseRecorder) {
	rec := httptest.NewRecorder()

	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(method, target, body)

	if body != nil {
		c.Request.Header.Set("Content-Type", "application/json")
	}

	return c, rec
}

func TestWriteJSON(t *testing.T) {
	t.Run("writes compact json", func(t *testing.T) {
		ctx, rec := newTestContext(http.MethodGet, "/", nil)

		if err := writeJSON(ctx, http.StatusOK, map[string]any{"id": 1}); err != nil {
			t.Fatalf("writeJSON() error = %v", err)
		}

		if got := rec.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want %q", got, "application/json")
		}

		if got, want := rec.Body.String(), "{\"id\":1}\n"; got != want {
			t.Fatalf("body = %q, want %q", got, want)
		}
	})

	t.Run("keeps an existing content type", func(t *testing.T) {
		ctx, rec := newTestContext(http.MethodGet, "/", nil)
		ctx.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")

		if err := writeJSON(ctx, http.StatusOK, map[string]any{"id": 1}); err != nil {
			t.Fatalf("writeJSON() error = %v", err)
		}

		if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
			t.Fatalf("Content-Type = %q", got)
		}
	})

	t.Run("indents the body when the request asks for it", func(t *testing.T) {
		ctx, rec := newTestContext(http.MethodGet, "/?pretty", nil)

		if err := writeJSON(ctx, http.StatusOK, map[string]any{"id": 1}); err != nil {
			t.Fatalf("writeJSON() error = %v", err)
		}

		if got, want := rec.Body.String(), "{\n  \"id\": 1\n}\n"; got != want {
			t.Fatalf("body = %q, want %q", got, want)
		}
	})

	t.Run("indents the body in debug mode", func(t *testing.T) {
		ctx, rec := newTestContext(http.MethodGet, "/", nil)
		ctx.Set(types.DebugModeContextKey.String(), true)

		if err := writeJSON(ctx, http.StatusOK, map[string]any{"id": 1}); err != nil {
			t.Fatalf("writeJSON() error = %v", err)
		}

		if got, want := rec.Body.String(), "{\n  \"id\": 1\n}\n"; got != want {
			t.Fatalf("body = %q, want %q", got, want)
		}
	})
}
