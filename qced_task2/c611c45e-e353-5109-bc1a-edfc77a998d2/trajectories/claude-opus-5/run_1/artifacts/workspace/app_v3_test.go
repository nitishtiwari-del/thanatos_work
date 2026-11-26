package fiber

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_App_Routing(t *testing.T) {
	t.Parallel()

	app := New()
	app.Get("/", func(c Ctx) error {
		return c.SendString("root")
	})
	app.Get("/user/:id", func(c Ctx) error {
		return c.SendString("id=" + c.Params("id"))
	})
	app.Route("/api").Get(func(c Ctx) error {
		return c.SendString("api-get")
	}).Post(func(c Ctx) error {
		return c.SendString("api-post")
	})

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{MethodGet, "/", "root"},
		{MethodGet, "/user/42", "id=42"},
		{MethodGet, "/api", "api-get"},
		{MethodPost, "/api", "api-post"},
	} {
		resp, err := app.Test(httptest.NewRequest(tc.method, tc.path, nil))
		require.NoError(t, err)
		require.Equal(t, StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, tc.body, string(body))
	}
}

func Test_App_Use_Mount(t *testing.T) {
	t.Parallel()

	sub := New()
	sub.Get("/hello", func(c Ctx) error {
		return c.SendString("sub")
	})

	app := New()
	app.Use("/sub", sub)

	resp, err := app.Test(httptest.NewRequest(MethodGet, "/sub/hello", nil))
	require.NoError(t, err)
	require.Equal(t, StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, "sub", string(body))
}

func Test_Ctx_Generic_Accessors(t *testing.T) {
	t.Parallel()

	app := New()
	app.Get("/n/:id", func(c Ctx) error {
		require.Equal(t, 7, Params[int](c, "id"))
		require.Equal(t, 3, Query[int](c, "page", 3))
		require.True(t, Query[bool](c, "flag"))
		require.Equal(t, "v", GetReqHeader[string](c, "X-Test"))

		return c.SendStatus(StatusNoContent)
	})

	req := httptest.NewRequest(MethodGet, "/n/7?flag=true", nil)
	req.Header.Set("X-Test", "v")

	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, StatusNoContent, resp.StatusCode)
}

func Test_Ctx_Redirect(t *testing.T) {
	t.Parallel()

	app := New()
	app.Get("/old", func(c Ctx) error {
		return c.Redirect().Status(StatusMovedPermanently).To("/new")
	})
	app.Get("/named", func(c Ctx) error {
		return c.Redirect().Route("target", RedirectConfig{Params: Map{"id": 1}})
	})
	app.Get("/t/:id", func(c Ctx) error {
		return c.SendString("t")
	}).Name("target")

	resp, err := app.Test(httptest.NewRequest(MethodGet, "/old", nil))
	require.NoError(t, err)
	require.Equal(t, StatusMovedPermanently, resp.StatusCode)
	require.Equal(t, "/new", resp.Header.Get(HeaderLocation))

	resp, err = app.Test(httptest.NewRequest(MethodGet, "/named", nil))
	require.NoError(t, err)
	require.Equal(t, StatusFound, resp.StatusCode)
	require.Equal(t, "/t/1", resp.Header.Get(HeaderLocation))
}

func Test_Bind_Body_JSON(t *testing.T) {
	t.Parallel()

	type payload struct {
		Name string `json:"name"`
	}

	app := New()
	app.Post("/", func(c Ctx) error {
		var out payload
		if err := c.Bind().Body(&out); err != nil {
			return err
		}
		return c.SendString(out.Name)
	})

	req := httptest.NewRequest(MethodPost, "/", strings.NewReader(`{"name":"fiber"}`))
	req.Header.Set(HeaderContentType, MIMEApplicationJSON)

	resp, err := app.Test(req)
	require.NoError(t, err)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, "fiber", string(body))
}

func Test_Bind_Query_And_URI(t *testing.T) {
	t.Parallel()

	type query struct {
		Page int `query:"page"`
	}
	type uri struct {
		ID int `uri:"id"`
	}

	app := New()
	app.Get("/u/:id", func(c Ctx) error {
		var q query
		require.NoError(t, c.Bind().Query(&q))
		require.Equal(t, 2, q.Page)

		var u uri
		require.NoError(t, c.Bind().URI(&u))
		require.Equal(t, 9, u.ID)

		return c.SendStatus(StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(MethodGet, "/u/9?page=2", nil))
	require.NoError(t, err)
	require.Equal(t, StatusOK, resp.StatusCode)
}

func Test_App_State(t *testing.T) {
	t.Parallel()

	app := New()
	app.State().Set("answer", 42)

	app.Get("/", func(c Ctx) error {
		v, ok := GetState[int](c.App().State(), "answer")
		require.True(t, ok)
		require.Equal(t, 42, v)

		return c.SendStatus(StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(MethodGet, "/", nil))
	require.NoError(t, err)
	require.Equal(t, StatusOK, resp.StatusCode)
}

func Test_Ctx_Format(t *testing.T) {
	t.Parallel()

	app := New()
	app.Get("/", func(c Ctx) error {
		return c.Format(
			ResFmt{MediaType: MIMETextPlain, Handler: func(c Ctx) error { return c.SendString("plain") }},
			ResFmt{MediaType: MIMEApplicationJSON, Handler: func(c Ctx) error { return c.JSON(Map{"k": "v"}) }},
		)
	})

	req := httptest.NewRequest(MethodGet, "/", nil)
	req.Header.Set(HeaderAccept, MIMEApplicationJSON)

	resp, err := app.Test(req)
	require.NoError(t, err)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.JSONEq(t, `{"k":"v"}`, string(body))
}

func Test_Ctx_Scheme_And_Protocol(t *testing.T) {
	t.Parallel()

	app := New()
	app.Get("/", func(c Ctx) error {
		require.Equal(t, "http", c.Scheme())
		require.Equal(t, "HTTP/1.1", c.Protocol())
		require.Equal(t, "example.com", c.Hostname())

		return c.SendStatus(StatusOK)
	})

	req := httptest.NewRequest(MethodGet, "http://example.com/", nil)

	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, StatusOK, resp.StatusCode)
}

func Test_App_CustomCtx(t *testing.T) {
	t.Parallel()

	app := New()
	app.NewCtxFunc(func(app *App) CustomCtx {
		return &customCtx{DefaultCtx: *NewDefaultCtx(app)}
	})
	app.Get("/", func(c Ctx) error {
		return c.SendString(c.Params("unknown"))
	})

	resp, err := app.Test(httptest.NewRequest(MethodGet, "/", nil))
	require.NoError(t, err)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, "custom", string(body))
}

type customCtx struct {
	DefaultCtx
}

func (c *customCtx) Params(key string, defaultValue ...string) string {
	if v := c.DefaultCtx.Params(key, defaultValue...); v != "" {
		return v
	}
	return "custom"
}
