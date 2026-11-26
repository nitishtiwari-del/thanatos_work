package app_gin_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/app_gin"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/httperror"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/response"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

const (
	notFoundBody = `{"code":404,"message":"not_found","error":"resource not found"}` + "\n"

	methodNotAllowedBody = `{"code":500,"message":"internal_server_error","error":"code=405, message=Method Not Allowed"}` + "\n"
)

// newEngine builds an engine with the routes the behaviour of the router is
// verified with.
func newEngine(t *testing.T, opts ...app_gin.GinOptionFn) *app_gin.Engine {
	t.Helper()

	engine := app_gin.GinConfig{Port: "8080"}.New(opts...)

	api := engine.Group("/api/v1")
	api.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
		c.Writer.WriteHeaderNow()
	})
	api.POST("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
		c.Writer.WriteHeaderNow()
	})
	api.GET("/echo/:value", func(c *gin.Context) {
		response.SuccessBuilder(c.Param("value")).Send(c)
	})

	return engine
}

// do runs a request through the engine.
func do(engine *app_gin.Engine, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	return rec
}

func TestEngine_MatchesPathsVerbatim(t *testing.T) {
	engine := newEngine(t)

	for _, path := range []string{
		"/api/v1/ping/",
		"/api/v1//ping",
		"/API/V1/PING",
		"/api/v1/p%69ng",
		"/api/v1/../api/v1/ping",
	} {
		t.Run(path, func(t *testing.T) {
			rec := do(engine, http.MethodGet, path, nil)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
			}

			if rec.Body.String() != notFoundBody {
				t.Fatalf("body = %q, want %q", rec.Body.String(), notFoundBody)
			}
		})
	}
}

func TestEngine_PassesPathParametersAsMatched(t *testing.T) {
	engine := newEngine(t)

	tests := map[string]string{
		"/api/v1/echo/john%40example.com": "john%40example.com",
		"/api/v1/echo/a%2Fb":              "a%2Fb",
		"/api/v1/echo/caf%C3%A9":          "café",
		"/api/v1/echo/plain":              "plain",
	}

	for path, want := range tests {
		t.Run(path, func(t *testing.T) {
			rec := do(engine, http.MethodGet, path, nil)

			want := `{"code":200,"message":"success","data":"` + want + `"}` + "\n"
			if rec.Body.String() != want {
				t.Fatalf("body = %q, want %q", rec.Body.String(), want)
			}
		})
	}
}

func TestEngine_RendersNotFoundWithCacheHeaders(t *testing.T) {
	engine := newEngine(t)

	rec := do(engine, http.MethodGet, "/api/v1/nope", nil)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}

	if got := rec.Header().Get("Cache-Control"); got != "no-cache, max-age=120, must-revalidate" {
		t.Fatalf("Cache-Control = %q", got)
	}

	for _, header := range []string{"Expires", "Last-Modified"} {
		if rec.Header().Get(header) == "" {
			t.Fatalf("%s header is missing", header)
		}
	}
}

func TestEngine_MethodNotAllowed(t *testing.T) {
	engine := newEngine(t)

	rec := do(engine, http.MethodDelete, "/api/v1/ping", nil)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	if rec.Body.String() != methodNotAllowedBody {
		t.Fatalf("body = %q, want %q", rec.Body.String(), methodNotAllowedBody)
	}

	if got := rec.Header().Get("Allow"); got != "OPTIONS, GET, POST" {
		t.Fatalf("Allow = %q, want %q", got, "OPTIONS, GET, POST")
	}
}

func TestEngine_Options(t *testing.T) {
	engine := newEngine(t)

	t.Run("reports the methods of a known path", func(t *testing.T) {
		rec := do(engine, http.MethodOptions, "/api/v1/ping", nil)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}

		if rec.Body.Len() != 0 {
			t.Fatalf("body = %q, want empty", rec.Body.String())
		}

		if got := rec.Header().Get("Content-Type"); got != "" {
			t.Fatalf("Content-Type = %q, want none", got)
		}

		if got := rec.Header().Get("Allow"); got != "OPTIONS, GET, POST" {
			t.Fatalf("Allow = %q", got)
		}
	})

	t.Run("reports no methods for an unknown path", func(t *testing.T) {
		rec := do(engine, http.MethodOptions, "/api/v1/nope", nil)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}

		if got := rec.Header().Get("Allow"); got != "" {
			t.Fatalf("Allow = %q, want none", got)
		}
	})
}

func TestEngine_GroupMiddlewareRunsForUnmatchedPaths(t *testing.T) {
	engine := app_gin.GinConfig{}.New()

	api := engine.Group("/api/v1")

	var guarded int

	guard := func(c *gin.Context) { guarded++ }

	users := api.Group("/user", guard)
	users.GET("/:id/detail", func(c *gin.Context) {
		c.Status(http.StatusOK)
		c.Writer.WriteHeaderNow()
	})

	tests := []struct {
		name, method, path string
		wantGuard          int
	}{
		{name: "unknown path below the group", method: http.MethodGet, path: "/api/v1/user/nope", wantGuard: 1},
		{name: "wrong method below the group", method: http.MethodPost, path: "/api/v1/user/1/detail", wantGuard: 1},
		{name: "group prefix itself", method: http.MethodGet, path: "/api/v1/user", wantGuard: 1},
		{name: "path next to the group", method: http.MethodGet, path: "/api/v1/userx", wantGuard: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			guarded = 0

			rec := do(engine, tt.method, tt.path, nil)

			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
			}

			if rec.Body.String() != notFoundBody {
				t.Fatalf("body = %q, want %q", rec.Body.String(), notFoundBody)
			}

			if got := rec.Header().Get("Allow"); got != "" {
				t.Fatalf("Allow = %q, want none", got)
			}

			if guarded != tt.wantGuard {
				t.Fatalf("group middleware ran %d times, want %d", guarded, tt.wantGuard)
			}
		})
	}
}

func TestEngine_RecoversPanic(t *testing.T) {
	engine := app_gin.GinConfig{}.New()

	api := engine.Group("/api/v1")
	api.GET("/boom", func(c *gin.Context) { panic("boom") })
	api.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
		c.Writer.WriteHeaderNow()
	})

	rec := do(engine, http.MethodGet, "/api/v1/boom", nil)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	want := `{"code":500,"message":"internal_server_error","error":"boom"}` + "\n"
	if rec.Body.String() != want {
		t.Fatalf("body = %q, want %q", rec.Body.String(), want)
	}

	if got := rec.Header().Get("Cache-Control"); got != "" {
		t.Fatalf("Cache-Control = %q, want none", got)
	}

	// The engine keeps serving the other routes.
	if rec := do(engine, http.MethodGet, "/api/v1/ping", nil); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestEngine_RendersErrorsReportedByHandlers(t *testing.T) {
	engine := app_gin.GinConfig{}.New()

	api := engine.Group("/api/v1")
	api.GET("/conflict", func(c *gin.Context) {
		c.Error(response.Conflict(errors.New("already exists"))) // reported to the chain on purpose
	})
	api.GET("/teapot", func(c *gin.Context) {
		c.Error(httperror.NewHTTPError(http.StatusTeapot, "i am a teapot")) // reported to the chain on purpose
	})

	t.Run("application error", func(t *testing.T) {
		rec := do(engine, http.MethodGet, "/api/v1/conflict", nil)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusConflict)
		}

		want := `{"code":409,"message":"conflict","error":"already exists"}` + "\n"
		if rec.Body.String() != want {
			t.Fatalf("body = %q, want %q", rec.Body.String(), want)
		}
	})

	t.Run("http error", func(t *testing.T) {
		rec := do(engine, http.MethodGet, "/api/v1/teapot", nil)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}

		want := `{"code":500,"message":"internal_server_error","error":"code=418, message=i am a teapot"}` + "\n"
		if rec.Body.String() != want {
			t.Fatalf("body = %q, want %q", rec.Body.String(), want)
		}
	})
}

func TestEngine_IndentsResponsesInDebugMode(t *testing.T) {
	engine := app_gin.GinConfig{Debug: true}.New()

	api := engine.Group("/api/v1")
	api.GET("/data", func(c *gin.Context) {
		response.SuccessBuilder(nil).Send(c)
	})

	rec := do(engine, http.MethodGet, "/api/v1/data", nil)

	want := "{\n  \"code\": 200,\n  \"message\": \"success\"\n}\n"
	if rec.Body.String() != want {
		t.Fatalf("body = %q, want %q", rec.Body.String(), want)
	}
}

func TestEngine_CORS(t *testing.T) {
	engine := newEngine(t, app_gin.WithCORS(app_gin.CORSConfig{
		AllowOrigins:  []string{"https://*.example.com"},
		AllowHeaders:  []string{"Authorization", "Content-Type"},
		ExposeHeaders: []string{"X-Request-ID"},
		MaxAge:        3600,
	}))

	t.Run("allowed simple request", func(t *testing.T) {
		rec := do(engine, http.MethodGet, "/api/v1/ping", map[string]string{"Origin": "https://app.example.com"})

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
			t.Fatalf("Access-Control-Allow-Origin = %q", got)
		}

		if got := rec.Header().Get("Access-Control-Expose-Headers"); got != "X-Request-ID" {
			t.Fatalf("Access-Control-Expose-Headers = %q", got)
		}
	})

	t.Run("allowed preflight", func(t *testing.T) {
		rec := do(engine, http.MethodOptions, "/api/v1/ping", map[string]string{"Origin": "https://app.example.com"})

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}

		// Without configured methods the preflight reports the methods of the path.
		if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "OPTIONS, GET, POST" {
			t.Fatalf("Access-Control-Allow-Methods = %q", got)
		}

		if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "Authorization,Content-Type" {
			t.Fatalf("Access-Control-Allow-Headers = %q", got)
		}

		if got := rec.Header().Get("Access-Control-Max-Age"); got != "3600" {
			t.Fatalf("Access-Control-Max-Age = %q", got)
		}

		if got := rec.Header().Values("Vary"); strings.Join(got, "|") != "Origin|Access-Control-Request-Method|Access-Control-Request-Headers" {
			t.Fatalf("Vary = %v", got)
		}
	})

	t.Run("preflight for a path without routes", func(t *testing.T) {
		rec := do(engine, http.MethodOptions, "/api/v1/nope", map[string]string{"Origin": "https://app.example.com"})

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}

		if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "GET,HEAD,PUT,PATCH,POST,DELETE" {
			t.Fatalf("Access-Control-Allow-Methods = %q", got)
		}
	})

	t.Run("origin that is not allowed", func(t *testing.T) {
		rec := do(engine, http.MethodGet, "/api/v1/ping", map[string]string{"Origin": "https://example.com"})

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("Access-Control-Allow-Origin = %q, want none", got)
		}
	})
}

func TestEngine_ServesRequestsWithTracing(t *testing.T) {
	engine := newEngine(t, app_gin.WithTracing("golang-clean-architecture"))

	rec := do(engine, http.MethodGet, "/api/v1/ping", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestEngine_RegistersRequestMetrics(t *testing.T) {
	engine := newEngine(t)

	do(engine, http.MethodGet, "/api/v1/ping", nil)

	metrics, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gathering metrics: %v", err)
	}

	want := map[string]bool{
		"http_requests_total":           false,
		"http_request_duration_seconds": false,
		"http_request_size_bytes":       false,
		"http_response_size_bytes":      false,
	}

	for _, metric := range metrics {
		if _, ok := want[metric.GetName()]; ok {
			want[metric.GetName()] = true
		}
	}

	for name, found := range want {
		if !found {
			t.Errorf("metric %s is not registered", name)
		}
	}
}
