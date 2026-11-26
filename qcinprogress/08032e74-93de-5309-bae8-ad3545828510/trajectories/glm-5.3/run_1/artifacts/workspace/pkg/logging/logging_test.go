package logging_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/logging"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// newTestLogger returns a zerolog.Logger that writes JSON to the provided buffer.
func newTestLogger(buf *bytes.Buffer) *zerolog.Logger {
	l := zerolog.New(buf)
	return &l
}

// newRouter builds a gin engine running the given logging options.
func newRouter(opts ...logging.LoggingOption) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(logging.Middleware(opts...))

	return router
}

// loggedFields unmarshals the first JSON log line from buf.
func loggedFields(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var fields map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &fields); err != nil {
		t.Fatalf("failed to parse log output %q: %v", buf.String(), err)
	}
	return fields
}

func TestMiddleware_LogsRequest(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	router := newRouter(logging.WithLogger(logger))
	router.GET("/api/test", func(c *gin.Context) {
		c.String(http.StatusOK, `{"ok":true}`)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/test", nil))

	fields := loggedFields(t, buf)
	if fields["method"] != "GET" {
		t.Errorf("method = %v, want GET", fields["method"])
	}
	if fields["uri"] != "/api/test" {
		t.Errorf("uri = %v, want /api/test", fields["uri"])
	}
}

func TestMiddleware_SetsRequestIDHeader(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	router := newRouter(logging.WithLogger(logger))
	router.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Header().Get("X-Request-ID") == "" {
		t.Error("expected X-Request-ID response header to be set")
	}
}

func TestMiddleware_PropagatesExistingRequestID(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	router := newRouter(logging.WithLogger(logger))
	router.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "existing-id")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-ID"); got != "existing-id" {
		t.Errorf("X-Request-ID = %q, want %q", got, "existing-id")
	}
}

func TestMiddleware_StoresRequestIDInContext(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	var capturedID any

	router := newRouter(logging.WithLogger(logger))
	router.GET("/", func(c *gin.Context) {
		capturedID = c.Request.Context().Value(logging.RequestIDContextKey)
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "ctx-id")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if capturedID != "ctx-id" {
		t.Errorf("context request ID = %v, want ctx-id", capturedID)
	}
}

func TestMiddleware_SkipsIgnoredPath(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	ip, _ := logging.NewIgnoredPatterns([]string{`^/ping$`})

	router := newRouter(logging.WithLogger(logger), logging.WithIgnoredPatterns(ip))
	router.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))

	if buf.Len() > 0 {
		t.Errorf("expected no log output for ignored path, got: %s", buf.String())
	}
}

func TestMiddleware_LogsStatus(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	router := newRouter(logging.WithLogger(logger))
	router.GET("/", func(c *gin.Context) {
		c.Status(http.StatusCreated)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	fields := loggedFields(t, buf)
	// JSON numbers unmarshal as float64.
	if status, ok := fields["status"].(float64); !ok || int(status) != http.StatusCreated {
		t.Errorf("status = %v, want %d", fields["status"], http.StatusCreated)
	}
}

func TestMiddleware_LogsRequestBody(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	body := `{"name":"dave"}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	router := newRouter(logging.WithLogger(logger))
	router.POST("/users", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	fields := loggedFields(t, buf)
	reqBody, ok := fields["request_body"].(map[string]any)
	if !ok {
		t.Fatalf("request_body is not a map: %v", fields["request_body"])
	}
	if reqBody["name"] != "dave" {
		t.Errorf("request_body.name = %v, want dave", reqBody["name"])
	}
}

func TestMiddleware_MasksRequestBody(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	body := `{"username":"alice","password":"secret"}`
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	router := newRouter(logging.WithLogger(logger), logging.WithMaskedKeys("password"))
	router.POST("/login", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	fields := loggedFields(t, buf)
	reqBody := fields["request_body"].(map[string]any)
	if reqBody["password"] != "*****" {
		t.Errorf("password should be masked in log, got %v", reqBody["password"])
	}
}

func TestMiddleware_LogsResponseBody(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	router := newRouter(logging.WithLogger(logger))
	router.GET("/", func(c *gin.Context) {
		c.Writer.Header().Set("Content-Type", "application/json")
		c.Writer.WriteHeader(http.StatusOK)
		_, _ = c.Writer.Write([]byte(`{"result":"ok"}`))
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	fields := loggedFields(t, buf)
	respBody, ok := fields["response_body"].(map[string]any)
	if !ok {
		t.Fatalf("response_body is not a map: %v", fields["response_body"])
	}
	if respBody["result"] != "ok" {
		t.Errorf("response_body.result = %v, want ok", respBody["result"])
	}
}

func TestMiddleware_OmitsResponseBodyForNonJSON(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	router := newRouter(logging.WithLogger(logger))
	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "plain text")
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	fields := loggedFields(t, buf)
	if _, exists := fields["response_body"]; exists {
		t.Error("response_body should be absent for non-JSON responses")
	}
}

func TestMiddleware_LogsLatency(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	router := newRouter(logging.WithLogger(logger))
	router.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	fields := loggedFields(t, buf)
	if _, ok := fields["latency"]; !ok {
		t.Error("expected latency field in log")
	}
	if _, ok := fields["latency_human"]; !ok {
		t.Error("expected latency_human field in log")
	}
}

func TestMiddleware_PassesResponseThroughUnchanged(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	router := newRouter(logging.WithLogger(logger))
	router.GET("/", func(c *gin.Context) {
		c.String(http.StatusTeapot, "short and stout")
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusTeapot {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusTeapot)
	}
	if rec.Body.String() != "short and stout" {
		t.Errorf("body = %q, want %q", rec.Body.String(), "short and stout")
	}
}
