package client

import (
	"net"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

// serve starts app on a loopback listener and returns its base URL.
func serve(t *testing.T, app *fiber.App) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	go func() {
		_ = app.Listener(ln, fiber.ListenConfig{ //nolint:errcheck // the listener is closed by the shutdown below
			DisableStartupMessage:          true,
			DisableGracefulShutdownSignals: true,
		})
	}()

	t.Cleanup(func() {
		require.NoError(t, app.Shutdown())
	})

	// Give the server a moment to start accepting connections.
	time.Sleep(50 * time.Millisecond)

	return "http://" + ln.Addr().String()
}

func Test_Client_Get(t *testing.T) {
	t.Parallel()

	app := fiber.New()
	app.Get("/hello", func(c fiber.Ctx) error {
		return c.SendString("hello " + c.Query("name"))
	})

	base := serve(t, app)

	resp, err := New().SetBaseURL(base).Get("/hello", Config{
		Param: map[string]string{"name": "fiber"},
	})
	require.NoError(t, err)
	defer resp.Close()

	require.Equal(t, fiber.StatusOK, resp.StatusCode())
	require.Equal(t, "hello fiber", resp.String())
}

func Test_Client_Post_JSON(t *testing.T) {
	t.Parallel()

	type payload struct {
		Name string `json:"name"`
	}

	app := fiber.New()
	app.Post("/echo", func(c fiber.Ctx) error {
		var in payload
		if err := c.Bind().Body(&in); err != nil {
			return err
		}
		return c.JSON(in)
	})

	base := serve(t, app)

	resp, err := New().SetBaseURL(base).Post("/echo", Config{Body: payload{Name: "fiber"}})
	require.NoError(t, err)
	defer resp.Close()

	var out payload
	require.NoError(t, resp.JSON(&out))
	require.Equal(t, "fiber", out.Name)
}

func Test_Client_Request_Builder(t *testing.T) {
	t.Parallel()

	app := fiber.New()
	app.Put("/user/:id", func(c fiber.Ctx) error {
		return c.SendString(c.Params("id") + ":" + c.Get("X-Token") + ":" + c.FormValue("role"))
	})

	base := serve(t, app)

	client := New().SetBaseURL(base).SetHeader("X-Token", "secret")

	resp, err := client.R().
		SetMethod(fiber.MethodPut).
		SetURL("/user/:id").
		SetPathParam("id", "7").
		SetFormData("role", "admin").
		Send()
	require.NoError(t, err)
	defer resp.Close()

	require.Equal(t, "7:secret:admin", resp.String())
}

func Test_Client_Hooks(t *testing.T) {
	t.Parallel()

	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString(c.Get("X-Hook"))
	})

	base := serve(t, app)

	var seenStatus int
	client := New().SetBaseURL(base).
		AddRequestHook(func(_ *Client, req *Request) error {
			req.SetHeader("X-Hook", "on")
			return nil
		}).
		AddResponseHook(func(_ *Client, resp *Response, _ *Request) error {
			seenStatus = resp.StatusCode()
			return nil
		})

	resp, err := client.Get("/")
	require.NoError(t, err)
	defer resp.Close()

	require.Equal(t, "on", resp.String())
	require.Equal(t, fiber.StatusOK, seenStatus)
}

func Test_Client_Relative_URL_Without_BaseURL(t *testing.T) {
	t.Parallel()

	_, err := New().Get("/nope")
	require.ErrorIs(t, err, ErrURLFormat)
}
