package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DoWithLogic/golang-clean-architecture/config"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/app_gin"
)

// newUtilityServer serves the utility routes of the API from the repository root,
// where the swagger document lives.
func newUtilityServer(t *testing.T) *httptest.Server {
	t.Helper()
	t.Chdir("../..")

	s := &Server{
		cfg: config.Config{
			App: config.AppConfig{
				Host:   "api.example.com",
				Scheme: "https,http",
			},
		},
		engine: app_gin.GinConfig{}.New(),
	}

	s.registerUtilityRoutes(s.engine.Group("/api/v1"))

	server := httptest.NewServer(s.engine)
	t.Cleanup(server.Close)

	return server
}

// get performs a GET request and returns the response and its body.
func get(t *testing.T, server *httptest.Server, path string) (*http.Response, string) {
	t.Helper()

	res, err := server.Client().Get(server.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("reading body of GET %s: %v", path, err)
	}

	return res, string(body)
}

func TestPing(t *testing.T) {
	server := newUtilityServer(t)

	res, body := get(t, server, "/api/v1/ping")

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	if body != "Hello World 👋" {
		t.Fatalf("body = %q", body)
	}

	if got := res.Header.Get("Content-Type"); got != "text/plain; charset=UTF-8" {
		t.Fatalf("Content-Type = %q", got)
	}

	if got := res.Header.Get("Content-Length"); got != "16" {
		t.Fatalf("Content-Length = %q, want 16", got)
	}
}

func TestSwaggerDoc(t *testing.T) {
	server := newUtilityServer(t)

	res, body := get(t, server, "/api/v1/swagger/doc.json?ignored=1")

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	if got := res.Header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q", got)
	}

	var doc map[string]any
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		t.Fatalf("unmarshal swagger document: %v", err)
	}

	if doc["host"] != "api.example.com" {
		t.Fatalf("host = %v, want api.example.com", doc["host"])
	}

	schemes, ok := doc["schemes"].([]any)
	if !ok || len(schemes) != 2 || schemes[0] != "https" || schemes[1] != "http" {
		t.Fatalf("schemes = %v, want [https http]", doc["schemes"])
	}
}

func TestSwaggerUIIndex(t *testing.T) {
	server := newUtilityServer(t)

	res, body := get(t, server, "/api/v1/swagger/index.html")

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	if got := res.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}

	if !strings.Contains(body, `<div id="swagger-ui"></div>`) {
		t.Fatalf("body does not render the Swagger UI: %q", body)
	}

	if !strings.Contains(body, `docExpansion: "list"`) {
		t.Fatalf("body does not use the default configuration: %q", body)
	}
}

func TestSwaggerUIRedirectsToIndex(t *testing.T) {
	server := newUtilityServer(t)

	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	res, err := client.Get(server.URL + "/api/v1/swagger/")
	if err != nil {
		t.Fatalf("GET /api/v1/swagger/: %v", err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusMovedPermanently {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusMovedPermanently)
	}

	if got := res.Header.Get("Location"); got != "/api/v1/swagger//index.html" {
		t.Fatalf("Location = %q", got)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("reading body: %v", err)
	}

	if len(body) != 0 {
		t.Fatalf("body = %q, want empty", body)
	}
}

func TestSwaggerUIStaticAsset(t *testing.T) {
	server := newUtilityServer(t)

	res, body := get(t, server, "/api/v1/swagger/swagger-ui.css")

	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	if got := res.Header.Get("Content-Type"); got != "text/css; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}

	if len(body) == 0 {
		t.Fatal("asset body is empty")
	}
}

func TestSwaggerUIUnknownAsset(t *testing.T) {
	server := newUtilityServer(t)

	res, body := get(t, server, "/api/v1/swagger/nope.txt")

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusNotFound)
	}

	if body != "404 page not found\n" {
		t.Fatalf("body = %q", body)
	}

	if got := res.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
}

func TestSwaggerUIYAMLWithoutRegisteredDocument(t *testing.T) {
	server := newUtilityServer(t)

	res, body := get(t, server, "/api/v1/swagger/doc.yaml")

	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusInternalServerError)
	}

	if got := res.Header.Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}

	want := `{"code":500,"message":"internal_server_error","error":"no swag has yet been registered"}` + "\n"
	if body != want {
		t.Fatalf("body = %q, want %q", body, want)
	}
}

func TestSwaggerWithoutTrailingSlashIsNotFound(t *testing.T) {
	server := newUtilityServer(t)

	res, body := get(t, server, "/api/v1/swagger")

	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusNotFound)
	}

	want := `{"code":404,"message":"not_found","error":"resource not found"}` + "\n"
	if body != want {
		t.Fatalf("body = %q, want %q", body, want)
	}
}
