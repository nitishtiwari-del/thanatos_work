package binder_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/binder"
	"github.com/gin-gonic/gin"
)

type bindTarget struct {
	ID       int64  `param:"id"`
	Value    string `param:"value"`
	Search   string `query:"search"`
	Name     string `json:"name" xml:"name"`
	Disabled bool   `json:"disabled"`
}

// bind runs a request through a gin engine and binds it with the route that
// matched it, the way the handlers of the service do.
func bind(t *testing.T, method, route, target string, body io.Reader, contentType string) (bindTarget, error) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.UseRawPath = true
	engine.UnescapePathValues = false

	var (
		bound   bindTarget
		bindErr error
	)

	engine.Handle(method, route, func(c *gin.Context) {
		bindErr = binder.Bind(c, &bound)
	})

	req := httptest.NewRequest(method, target, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	engine.ServeHTTP(httptest.NewRecorder(), req)

	return bound, bindErr
}

func TestBind_PathParams(t *testing.T) {
	bound, err := bind(t, http.MethodGet, "/user/:id/detail", "/user/42/detail", nil, "")
	if err != nil {
		t.Fatalf("Bind() error = %v", err)
	}

	if bound.ID != 42 {
		t.Fatalf("ID = %d, want 42", bound.ID)
	}
}

func TestBind_EmptyPathParam(t *testing.T) {
	bound, err := bind(t, http.MethodGet, "/user/:id/detail", "/user//detail", nil, "")
	if err != nil {
		t.Fatalf("Bind() error = %v", err)
	}

	if bound.ID != 0 {
		t.Fatalf("ID = %d, want 0", bound.ID)
	}
}

func TestBind_PathParamIsNotUnescaped(t *testing.T) {
	bound, err := bind(t, http.MethodGet, "/user/:value/detail", "/user/john%40example.com/detail", nil, "")
	if err != nil {
		t.Fatalf("Bind() error = %v", err)
	}

	if bound.Value != "john%40example.com" {
		t.Fatalf("Value = %q, want the path parameter as matched", bound.Value)
	}
}

func TestBind_InvalidPathParam(t *testing.T) {
	_, err := bind(t, http.MethodGet, "/user/:id/detail", "/user/abc/detail", nil, "")
	if err == nil {
		t.Fatal("Bind() error = nil, want a bad request error")
	}

	want := `code=400, message=strconv.ParseInt: parsing "abc": invalid syntax, internal=strconv.ParseInt: parsing "abc": invalid syntax`
	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err.Error(), want)
	}
}

func TestBind_QueryParams(t *testing.T) {
	t.Run("bound for GET requests", func(t *testing.T) {
		bound, err := bind(t, http.MethodGet, "/users", "/users?search=john", nil, "")
		if err != nil {
			t.Fatalf("Bind() error = %v", err)
		}

		if bound.Search != "john" {
			t.Fatalf("Search = %q, want john", bound.Search)
		}
	})

	t.Run("ignored for POST requests", func(t *testing.T) {
		bound, err := bind(t, http.MethodPost, "/users", "/users?search=john", nil, "")
		if err != nil {
			t.Fatalf("Bind() error = %v", err)
		}

		if bound.Search != "" {
			t.Fatalf("Search = %q, want it to be ignored", bound.Search)
		}
	})
}

func TestBind_JSONBody(t *testing.T) {
	bound, err := bind(
		t,
		http.MethodPatch,
		"/user/:id/update",
		"/user/2/update",
		strings.NewReader(`{"ID":7,"name":"john"}`),
		"application/json",
	)
	if err != nil {
		t.Fatalf("Bind() error = %v", err)
	}

	if bound.Name != "john" {
		t.Fatalf("Name = %q, want john", bound.Name)
	}

	// The body is bound last and matches field names case-insensitively.
	if bound.ID != 7 {
		t.Fatalf("ID = %d, want the value of the body", bound.ID)
	}
}

func TestBind_JSONBodyErrors(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{
			name: "syntax error",
			body: `{"name":}`,
			want: "code=400, message=Syntax error: offset=9, error=invalid character '}' looking for beginning of value, internal=invalid character '}' looking for beginning of value",
		},
		{
			name: "truncated body",
			body: `{`,
			want: "code=400, message=unexpected EOF, internal=unexpected EOF",
		},
		{
			name: "type error",
			body: `{"disabled":"yes"}`,
			want: "code=400, message=Unmarshal type error: expected=bool, got=string, field=disabled, offset=17, internal=json: cannot unmarshal string into Go struct field bindTarget.disabled of type bool",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := bind(t, http.MethodPost, "/users", "/users", strings.NewReader(tt.body), "application/json")
			if err == nil {
				t.Fatal("Bind() error = nil, want a bad request error")
			}

			if err.Error() != tt.want {
				t.Fatalf("error = %q, want %q", err.Error(), tt.want)
			}
		})
	}
}

func TestBind_XMLBody(t *testing.T) {
	bound, err := bind(
		t,
		http.MethodPost,
		"/users",
		"/users",
		strings.NewReader(`<bindTarget><name>john</name></bindTarget>`),
		"text/xml",
	)
	if err != nil {
		t.Fatalf("Bind() error = %v", err)
	}

	if bound.Name != "john" {
		t.Fatalf("Name = %q, want john", bound.Name)
	}
}

func TestBind_UnsupportedMediaType(t *testing.T) {
	_, err := bind(t, http.MethodPost, "/users", "/users", strings.NewReader(`{}`), "text/csv")
	if err == nil {
		t.Fatal("Bind() error = nil, want an unsupported media type error")
	}

	want := "code=415, message=Unsupported Media Type"
	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err.Error(), want)
	}
}

func TestBind_EmptyBodyIsNotDecoded(t *testing.T) {
	bound, err := bind(t, http.MethodPost, "/user/:id/update", "/user/3/update", nil, "")
	if err != nil {
		t.Fatalf("Bind() error = %v", err)
	}

	if bound.ID != 3 {
		t.Fatalf("ID = %d, want 3", bound.ID)
	}
}
