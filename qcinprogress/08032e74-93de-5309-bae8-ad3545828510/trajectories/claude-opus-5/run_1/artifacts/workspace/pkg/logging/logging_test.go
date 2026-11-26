package logging_test

import (
	"bytes"
	"encoding/json"
	"io"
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

// serve runs a request through a gin engine that uses the given middleware and
// answers it with the given handler.
func serve(
	middleware gin.HandlerFunc,
	handler gin.HandlerFunc,
	method, path string,
	body io.Reader,
	headers map[string]string,
) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(middleware)
	engine.Handle(method, path, handler)

	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	return rec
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

	serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			c.String(http.StatusOK, `{"ok":true}`)
		},
		http.MethodGet, "/api/test", nil, nil,
	)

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

	rec := serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
		http.MethodGet, "/", nil, nil,
	)

	if rec.Header().Get("X-Request-ID") == "" {
		t.Error("expected X-Request-ID response header to be set")
	}
}

func TestMiddleware_PropagatesExistingRequestID(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	rec := serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
		http.MethodGet, "/", nil, map[string]string{"X-Request-ID": "existing-id"},
	)

	if got := rec.Header().Get("X-Request-ID"); got != "existing-id" {
		t.Errorf("X-Request-ID = %q, want %q", got, "existing-id")
	}
}

func TestMiddleware_StoresRequestIDInContext(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	var capturedID any

	serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			capturedID = c.Request.Context().Value(logging.RequestIDContextKey)
			c.Status(http.StatusOK)
		},
		http.MethodGet, "/", nil, map[string]string{"X-Request-ID": "ctx-id"},
	)

	if capturedID != "ctx-id" {
		t.Errorf("context request ID = %v, want ctx-id", capturedID)
	}
}

func TestMiddleware_SkipsIgnoredPath(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	ip, _ := logging.NewIgnoredPatterns([]string{`^/ping$`})

	serve(
		logging.Middleware(logging.WithLogger(logger), logging.WithIgnoredPatterns(ip)),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
		http.MethodGet, "/ping", nil, nil,
	)

	if buf.Len() > 0 {
		t.Errorf("expected no log output for ignored path, got: %s", buf.String())
	}
}

func TestMiddleware_LogsStatus(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	rec := serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			c.Status(http.StatusCreated)
		},
		http.MethodGet, "/", nil, nil,
	)

	if rec.Code != http.StatusCreated {
		t.Errorf("response status = %d, want %d", rec.Code, http.StatusCreated)
	}

	fields := loggedFields(t, buf)
	// JSON numbers unmarshal as float64.
	if status, ok := fields["status"].(float64); !ok || int(status) != http.StatusCreated {
		t.Errorf("status = %v, want %d", fields["status"], http.StatusCreated)
	}
}

func TestMiddleware_LogsRequestBody(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
		http.MethodPost, "/users", strings.NewReader(`{"name":"dave"}`), nil,
	)

	fields := loggedFields(t, buf)
	reqBody, ok := fields["request_body"].(map[string]any)
	if !ok {
		t.Fatalf("request_body is not a map: %v", fields["request_body"])
	}
	if reqBody["name"] != "dave" {
		t.Errorf("request_body.name = %v, want dave", reqBody["name"])
	}
}

func TestMiddleware_RestoresRequestBody(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	var read string

	serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			raw, err := io.ReadAll(c.Request.Body)
			if err != nil {
				t.Errorf("reading request body: %v", err)
			}

			read = string(raw)
			c.Status(http.StatusOK)
		},
		http.MethodPost, "/users", strings.NewReader(`{"name":"dave"}`), nil,
	)

	if read != `{"name":"dave"}` {
		t.Errorf("handler read %q, want the original request body", read)
	}
}

func TestMiddleware_MasksRequestBody(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	serve(
		logging.Middleware(logging.WithLogger(logger), logging.WithMaskedKeys("password")),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
		http.MethodPost, "/login", strings.NewReader(`{"username":"alice","password":"secret"}`), nil,
	)

	fields := loggedFields(t, buf)
	reqBody := fields["request_body"].(map[string]any)
	if reqBody["password"] != "*****" {
		t.Errorf("password should be masked in log, got %v", reqBody["password"])
	}
}

func TestMiddleware_LogsResponseBody(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	rec := serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			c.Writer.Header().Set("Content-Type", "application/json")
			c.Status(http.StatusOK)
			c.Writer.WriteString(`{"result":"ok"}`)
		},
		http.MethodGet, "/", nil, nil,
	)

	if rec.Body.String() != `{"result":"ok"}` {
		t.Errorf("response body = %q", rec.Body.String())
	}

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

	serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			c.String(http.StatusOK, "plain text")
		},
		http.MethodGet, "/", nil, nil,
	)

	fields := loggedFields(t, buf)
	if _, exists := fields["response_body"]; exists {
		t.Error("response_body should be absent for non-JSON responses")
	}
}

func TestMiddleware_LogsLatency(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	serve(
		logging.Middleware(logging.WithLogger(logger)),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
		http.MethodGet, "/", nil, nil,
	)

	fields := loggedFields(t, buf)
	if _, ok := fields["latency"]; !ok {
		t.Error("expected latency field in log")
	}
	if _, ok := fields["latency_human"]; !ok {
		t.Error("expected latency_human field in log")
	}
}

func TestMiddleware_PropagatesHandlerError(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newTestLogger(buf)

	gin.SetMode(gin.TestMode)

	want := http.ErrNotSupported

	var got []error

	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		c.Next()

		for _, err := range c.Errors {
			got = append(got, err.Err)
		}
	})
	engine.Use(logging.Middleware(logging.WithLogger(logger)))
	engine.GET("/", func(c *gin.Context) {
		c.Error(want) // the error is reported to the chain on purpose
	})

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if len(got) != 1 || got[0] != want {
		t.Errorf("handler errors = %v, want [%v]", got, want)
	}
}
