package app_gin_test

import (
	"net/http"
	"testing"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/app_gin"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/response"
	"github.com/gin-gonic/gin"
)

// jsonEngine returns an engine answering on /api/v1/detail with a JSON
// response containing an HTML character, so the escaping and the indentation
// are observable.
func jsonEngine(debug bool) *app_gin.Engine {
	gin.SetMode(gin.TestMode)

	e := app_gin.GinConfig{Debug: debug}.New()
	api := e.Group("/api/v1")
	api.GET("/detail", func(c *gin.Context) {
		_ = response.SuccessBuilder("a<b").Send(c)
	})

	return e
}

func TestEngine_JSONResponseIsCompactAndHTMLEscaped(t *testing.T) {
	resp := request(t, jsonEngine(false), http.MethodGet, "/api/v1/detail")

	want := "{\"code\":200,\"message\":\"success\",\"data\":\"a\\u003cb\"}\n"
	if got := readBody(t, resp); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	if contentType := resp.Header.Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, want %q", contentType, "application/json")
	}
}

func TestEngine_JSONResponseIsIndentedInDebugMode(t *testing.T) {
	resp := request(t, jsonEngine(true), http.MethodGet, "/api/v1/detail")

	want := "{\n  \"code\": 200,\n  \"message\": \"success\",\n  \"data\": \"a\\u003cb\"\n}\n"
	if got := readBody(t, resp); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestEngine_JSONResponseIsIndentedWithPrettyParameter(t *testing.T) {
	resp := request(t, jsonEngine(false), http.MethodGet, "/api/v1/detail?pretty=0")

	want := "{\n  \"code\": 200,\n  \"message\": \"success\",\n  \"data\": \"a\\u003cb\"\n}\n"
	if got := readBody(t, resp); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestEngine_PanicsAreRecoveredAsInternalServerError(t *testing.T) {
	e := app_gin.GinConfig{}.New()
	api := e.Group("/api/v1")
	api.GET("/panic", func(c *gin.Context) { panic("boom") })

	resp := request(t, e, http.MethodGet, "/api/v1/panic")

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}

	want := `{"code":500,"message":"internal_server_error","error":"boom"}` + "\n"
	if got := readBody(t, resp); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}

	// The engine keeps serving after the panic.
	resp = request(t, e, http.MethodGet, "/api/v1/panic")
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status after panic = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
}

func TestEngine_HEADIsNotImpliedByGET(t *testing.T) {
	resp := request(t, serve(t), http.MethodHead, "/api/v1/ping")

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
	if allow := resp.Header.Get("Allow"); allow != "OPTIONS, GET" {
		t.Errorf("Allow = %q, want %q", allow, "OPTIONS, GET")
	}
}

func TestEngine_UnknownMethodIsNotAllowed(t *testing.T) {
	resp := request(t, serve(t), "PROPFIND", "/api/v1/ping")

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
}

func TestEngine_EveryResponseCarriesVaryOrigin(t *testing.T) {
	resp := request(t, serve(t), http.MethodGet, "/api/v1/ping")

	if vary := resp.Header.Get("Vary"); vary != "Origin" {
		t.Errorf("Vary = %q, want %q", vary, "Origin")
	}
}
