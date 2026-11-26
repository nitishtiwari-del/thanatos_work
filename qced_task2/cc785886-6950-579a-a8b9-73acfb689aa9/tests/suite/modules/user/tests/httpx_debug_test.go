package tests

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/httpx"
	"github.com/stretchr/testify/require"
)

// The access log and the startup route table are not part of the HTTP contract,
// but they are what an operator reads, and gin printed both. These tests pin the
// formatter and the route table against gin's own column layout so a drift in
// either is caught here rather than in a log aggregator.

// captureStdout redirects the package writer to a temporary file for the
// duration of fn and returns everything written to it.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	file, err := os.CreateTemp(t.TempDir(), "httpx-stdout-*")
	require.NoError(t, err)

	previous := httpx.DefaultWriter
	httpx.DefaultWriter = file
	defer func() {
		httpx.DefaultWriter = previous
		require.NoError(t, file.Close())
	}()

	fn()

	written, err := os.ReadFile(file.Name())
	require.NoError(t, err)
	return string(written)
}

// debugMode puts the package in debug mode for one test. `go test` selects test
// mode by default, which is silent.
func debugMode(t *testing.T) {
	t.Helper()
	httpx.SetMode(httpx.DebugMode)
	t.Cleanup(func() { httpx.SetMode(httpx.TestMode) })
}

func TestHTTPX_AccessLogLineUsesGinsColumns(t *testing.T) {
	handler := httpx.Logger()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"ok": "yes"})
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/user?page=2", nil)
	request.RemoteAddr = "127.0.0.1:54321"

	logged := captureStdout(t, func() {
		handler.ServeHTTP(httptest.NewRecorder(), request)
	})

	require.True(t, strings.HasPrefix(logged, "[GIN] "), "line must carry gin's tag, got %q", logged)
	require.True(t, strings.HasSuffix(logged, "\n"), "line must end with a newline")

	// [GIN] 2026/09/09 - 17:10:22 | 200 |     123µs |       127.0.0.1 | GET      "/api/user?page=2"
	pattern := regexp.MustCompile(
		`^\[GIN\] \d{4}/\d{2}/\d{2} - \d{2}:\d{2}:\d{2} \| 200 \| +[0-9.]+(?:ns|µs|ms|s) \| {7}127\.0\.0\.1 \| GET {6}"/api/user\?page=2"\n$`)
	require.Regexp(t, pattern, logged)
}

func TestHTTPX_AccessLogTruncatesLatencyTheWayGinDoes(t *testing.T) {
	handler := httpx.Logger()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(12 * time.Millisecond)
		httpx.JSON(w, http.StatusOK, map[string]string{"ok": "yes"})
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/user", nil)
	request.RemoteAddr = "127.0.0.1:54321"

	logged := captureStdout(t, func() {
		handler.ServeHTTP(httptest.NewRecorder(), request)
	})

	// Above a millisecond gin truncates to 10µs, so at most two fractional
	// digits survive. Full precision would print six.
	require.Regexp(t, regexp.MustCompile(`\| +\d+(?:\.\d{1,2})?ms \|`), logged)
}

func TestHTTPX_AccessLogPrefersTheForwardedClientAddress(t *testing.T) {
	handler := httpx.Logger()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"ok": "yes"})
	}))

	cases := map[string]struct {
		headers  map[string]string
		expected string
	}{
		"socket address when nothing is forwarded": {expected: "127.0.0.1"},
		"leftmost entry of X-Forwarded-For": {
			headers:  map[string]string{"X-Forwarded-For": "203.0.113.7, 198.51.100.4"},
			expected: "203.0.113.7",
		},
		"X-Real-IP when X-Forwarded-For is absent": {
			headers:  map[string]string{"X-Real-IP": "203.0.113.9"},
			expected: "203.0.113.9",
		},
		"socket address when the forwarded value is not an address": {
			headers:  map[string]string{"X-Forwarded-For": "not-an-ip"},
			expected: "127.0.0.1",
		},
	}

	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/user", nil)
			request.RemoteAddr = "127.0.0.1:54321"
			for key, value := range testCase.headers {
				request.Header.Set(key, value)
			}

			logged := captureStdout(t, func() {
				handler.ServeHTTP(httptest.NewRecorder(), request)
			})

			require.Contains(t, logged, " "+testCase.expected+" |")
		})
	}
}

func TestHTTPX_StartupBannerReproducesGinsWarnings(t *testing.T) {
	debugMode(t)

	banner := captureStdout(t, func() { httpx.NewServer() })

	require.Contains(t, banner,
		"[GIN-debug] [WARNING] Creating an Engine instance with the Logger and Recovery middleware already attached.")
	require.Contains(t, banner,
		`[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.`)
	require.Contains(t, banner, " - using env:\texport GIN_MODE=release")
	require.Contains(t, banner, " - using code:\tgin.SetMode(gin.ReleaseMode)")
}

func TestHTTPX_RouteTableUsesGinsColumnsAndHandlerCounts(t *testing.T) {
	debugMode(t)

	guard := func(next http.Handler) http.Handler { return next }

	printed := captureStdout(t, func() {
		server := httpx.NewServer()
		server.Use(func(next http.Handler) http.Handler { return next })
		server.Get("/api/user", func(w http.ResponseWriter, _ *http.Request) {})
		server.With(guard).Get("/api/user/me", func(w http.ResponseWriter, _ *http.Request) {})
		server.With(guard).Put("/api/user/{id}", func(w http.ResponseWriter, _ *http.Request) {})
		server.With(guard).Delete("/api/user/{id}", func(w http.ResponseWriter, _ *http.Request) {})
		server.Post("/api/auth/login", func(w http.ResponseWriter, _ *http.Request) {})
		httpx.Static(server, "/assets", "./assets")
	})

	// gin padded the method to six columns and the path to twenty-five, and
	// counted every middleware that would run plus the handler itself.
	require.Regexp(t, regexp.MustCompile(`\[GIN-debug\] GET    /api/user                 --> .+ \(4 handlers\)`), printed)
	require.Regexp(t, regexp.MustCompile(`\[GIN-debug\] GET    /api/user/me              --> .+ \(5 handlers\)`), printed)
	require.Regexp(t, regexp.MustCompile(`\[GIN-debug\] PUT    /api/user/:id             --> .+ \(5 handlers\)`), printed)
	require.Regexp(t, regexp.MustCompile(`\[GIN-debug\] DELETE /api/user/:id             --> .+ \(5 handlers\)`), printed)
	require.Regexp(t, regexp.MustCompile(`\[GIN-debug\] POST   /api/auth/login           --> .+ \(4 handlers\)`), printed)

	// The static mount keeps httprouter's parameter name and is registered on
	// both GET and HEAD, as gin's Static did.
	require.Regexp(t, regexp.MustCompile(`\[GIN-debug\] GET    /assets/\*filepath         --> .+ \(4 handlers\)`), printed)
	require.Regexp(t, regexp.MustCompile(`\[GIN-debug\] HEAD   /assets/\*filepath         --> .+ \(4 handlers\)`), printed)
}

func TestHTTPX_RouteTablePrintsTheHandlerSymbol(t *testing.T) {
	debugMode(t)

	printed := captureStdout(t, func() {
		httpx.NewServer().Get("/api/user", namedHandler)
	})

	require.Contains(t, printed, "github.com/Caknoooo/go-gin-clean-starter/modules/user/tests.namedHandler")
}

func namedHandler(http.ResponseWriter, *http.Request) {}

func TestHTTPX_ListeningNoticeRepeatsGinsProxyWarning(t *testing.T) {
	debugMode(t)

	printed := captureStdout(t, func() { httpx.DebugPrintListening("0.0.0.0:8888") })

	require.Contains(t, printed,
		"[GIN-debug] [WARNING] You trusted all proxies, this is NOT safe. We recommend you to set a value.")
	require.Contains(t, printed, "[GIN-debug] Listening and serving HTTP on 0.0.0.0:8888")
}

func TestHTTPX_ReleaseModeSilencesTheBannerAndTheRouteTable(t *testing.T) {
	httpx.SetMode(httpx.ReleaseMode)
	t.Cleanup(func() { httpx.SetMode(httpx.TestMode) })

	require.False(t, httpx.IsDebugging())

	printed := captureStdout(t, func() {
		httpx.NewServer().Get("/api/user", namedHandler)
	})

	require.Empty(t, printed)
}

func TestHTTPX_SetModeRejectsAnUnknownMode(t *testing.T) {
	t.Cleanup(func() { httpx.SetMode(httpx.TestMode) })

	require.PanicsWithValue(t,
		"gin mode unknown: nonsense (available mode: debug release test)",
		func() { httpx.SetMode("nonsense") })
}
