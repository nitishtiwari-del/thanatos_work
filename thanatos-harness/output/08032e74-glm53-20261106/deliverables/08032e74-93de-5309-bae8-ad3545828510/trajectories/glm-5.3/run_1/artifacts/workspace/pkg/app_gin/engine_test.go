package app_gin_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/app_gin"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/ginhttp"
	"github.com/gin-gonic/gin"
)

// serve registers the routes of a minimal application on a new engine and
// returns it ready to serve requests.
func serve(t *testing.T, opts ...app_gin.GinOptionFn) http.Handler {
	t.Helper()

	gin.SetMode(gin.TestMode)

	e := app_gin.GinConfig{}.New(opts...)
	api := e.Group("/api/v1")
	api.GET("/ping", func(c *gin.Context) { _ = ginhttp.String(c, http.StatusOK, "Hello World 👋") })

	user := api.Group("/user", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusUnauthorized)
	})
	user.GET("/:id/detail", func(c *gin.Context) { _ = ginhttp.String(c, http.StatusOK, "detail "+c.Param("id")) })

	return e
}

// request sends the request through a real HTTP server, so the response is
// what the client receives on the wire.
func request(t *testing.T, handler http.Handler, method, target string) *http.Response {
	t.Helper()

	server := httptest.NewServer(handler)
	defer server.Close()

	req, err := http.NewRequest(method, server.URL+target, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })

	return resp
}

// readBody returns the response body.
func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return string(body)
}

func TestEngine_RoutesMatchPathExactly(t *testing.T) {
	tests := []struct {
		name   string
		target string
		status int
	}{
		{"matching path", "/api/v1/ping", http.StatusOK},
		{"trailing slash", "/api/v1/ping/", http.StatusNotFound},
		{"doubled slash", "/api/v1//ping", http.StatusNotFound},
		{"upper case", "/API/V1/PING", http.StatusNotFound},
		{"escaped character", "/api/v1/p%69ng", http.StatusNotFound},
		{"parent directory", "/api/v1/../ping", http.StatusNotFound},
		{"unknown path", "/api/v1/nope", http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resp := request(t, serve(t), http.MethodGet, test.target)
			if resp.StatusCode != test.status {
				t.Errorf("status = %d, want %d", resp.StatusCode, test.status)
			}
		})
	}
}

func TestEngine_WrongMethodIsServerErrorWithAllow(t *testing.T) {
	resp := request(t, serve(t), http.MethodPost, "/api/v1/ping")
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
	if allow := resp.Header.Get("Allow"); allow != "OPTIONS, GET" {
		t.Errorf("Allow = %q, want %q", allow, "OPTIONS, GET")
	}
}

func TestEngine_UnknownPathIsNotFound(t *testing.T) {
	resp := request(t, serve(t), http.MethodGet, "/api/v1/nope")

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, want %q", contentType, "application/json")
	}
	if cacheControl := resp.Header.Get("Cache-Control"); cacheControl != "no-cache, max-age=120, must-revalidate" {
		t.Errorf("Cache-Control = %q, want the cache revalidation headers", cacheControl)
	}

	want := `{"code":404,"message":"not_found","error":"resource not found"}` + "\n"
	if got := readBody(t, resp); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestEngine_ResponseBodyHasNoCacheHeaders(t *testing.T) {
	resp := request(t, serve(t), http.MethodGet, "/api/v1/ping")

	if resp.Header.Get("Cache-Control") != "" {
		t.Error("Cache-Control should not be set on responses written inside the chain")
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "text/plain; charset=UTF-8" {
		t.Errorf("Content-Type = %q, want %q", contentType, "text/plain; charset=UTF-8")
	}
	if length := resp.Header.Get("Content-Length"); length != "16" {
		t.Errorf("Content-Length = %q, want 16", length)
	}
}

func TestEngine_PreflightNeverReachesRoutesOrGroups(t *testing.T) {
	resp := request(t, serve(t), http.MethodOptions, "/api/v1/user/7/detail")

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}
	if resp.Header.Get("Content-Type") != "" {
		t.Error("Content-Type should not be set on OPTIONS responses")
	}
	if allow := resp.Header.Get("Allow"); allow != "" {
		t.Errorf("Allow = %q, want no Allow for paths of the group", allow)
	}
}

func TestEngine_GroupRunsMiddlewareForUnroutedPaths(t *testing.T) {
	for _, target := range []string{"/api/v1/user", "/api/v1/user/", "/api/v1/user/7/nope", "/api/v1/user/7/detail"} {
		resp := request(t, serve(t), http.MethodGet, target)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want %d", target, resp.StatusCode, http.StatusUnauthorized)
		}
	}
}

func TestEngine_GroupPathsOutsidePrefixArePlainNotFound(t *testing.T) {
	for _, target := range []string{"/api/v1/userx", "/api/v1/users/1"} {
		resp := request(t, serve(t), http.MethodGet, target)
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s: status = %d, want %d", target, resp.StatusCode, http.StatusNotFound)
		}
	}
}
