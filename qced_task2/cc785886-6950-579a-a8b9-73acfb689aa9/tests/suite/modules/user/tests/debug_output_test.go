package tests

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Caknoooo/go-gin-clean-starter/pkg/httpx"
	"github.com/stretchr/testify/require"
)

// Everything the process writes to standard output is part of what an operator
// reads, and the unmigrated project wrote three distinct things there: two
// startup warnings, one route-table row per registered route, and one access
// log line per request. The column widths, the padding and the ordering below
// are all load bearing; a reimplementation that prints the same facts in a
// different layout is a different observable.
//
// The access log formatter colourises only when its writer is a terminal, so
// every test here builds the middleware inside the capture, where the writer is
// a regular file and the output is therefore plain.

// logOnce runs one request through the access log middleware and returns the
// single line it wrote.
func logOnce(t *testing.T, method, target string, headers map[string]string, status int, remote string) string {
	t.Helper()

	request := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		request.Header.Set(k, v)
	}
	if remote != "" {
		request.RemoteAddr = remote
	}

	return captureStdout(t, func() {
		handler := httpx.Logger()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			httpx.JSON(w, status, map[string]string{"ok": "yes"})
		}))
		handler.ServeHTTP(httptest.NewRecorder(), request)
	})
}

// logFields splits a captured line on its pipe separators.
func logFields(t *testing.T, line string) []string {
	t.Helper()
	require.True(t, strings.HasSuffix(line, "\n"), "line must end with a newline")
	parts := strings.Split(strings.TrimSuffix(line, "\n"), "|")
	require.Len(t, parts, 5, "line must carry four separators: %q", line)
	return parts
}

// --- the access log line, field by field ---

func TestDebugOut_TheLogLineCarriesTheFrameworkTag(t *testing.T) {
	require.True(t, strings.HasPrefix(logOnce(t, http.MethodGet, "/x", nil, 200, ""), "[GIN] "))
}

func TestDebugOut_TheLogLineEndsWithExactlyOneNewline(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", nil, 200, "")
	require.True(t, strings.HasSuffix(line, "\n"))
	require.False(t, strings.HasSuffix(line, "\n\n"))
}

func TestDebugOut_TheLogLineHasFourSeparators(t *testing.T) {
	require.Len(t, logFields(t, logOnce(t, http.MethodGet, "/x", nil, 200, "")), 5)
}

func TestDebugOut_TheTimestampUsesSlashesAndADash(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", nil, 200, "")
	require.Regexp(t, regexp.MustCompile(`^\[GIN\] \d{4}/\d{2}/\d{2} - \d{2}:\d{2}:\d{2} \|`), line)
}

func TestDebugOut_TheTimestampCarriesNoTimezone(t *testing.T) {
	first := logFields(t, logOnce(t, http.MethodGet, "/x", nil, 200, ""))[0]
	require.NotContains(t, first, "+")
	require.NotContains(t, first, "UTC")
}

func TestDebugOut_TheStatusFieldIsThreeWidePadded(t *testing.T) {
	require.Equal(t, " 200 ", logFields(t, logOnce(t, http.MethodGet, "/x", nil, 200, ""))[1])
}

func TestDebugOut_AClientErrorStatusKeepsTheSameWidth(t *testing.T) {
	require.Equal(t, " 404 ", logFields(t, logOnce(t, http.MethodGet, "/x", nil, 404, ""))[1])
}

func TestDebugOut_AServerErrorStatusKeepsTheSameWidth(t *testing.T) {
	require.Equal(t, " 500 ", logFields(t, logOnce(t, http.MethodGet, "/x", nil, 500, ""))[1])
}

func TestDebugOut_ARedirectStatusKeepsTheSameWidth(t *testing.T) {
	require.Equal(t, " 301 ", logFields(t, logOnce(t, http.MethodGet, "/x", nil, 301, ""))[1])
}

func TestDebugOut_ABodilessStatusIsStillLogged(t *testing.T) {
	require.Equal(t, " 204 ", logFields(t, logOnce(t, http.MethodGet, "/x", nil, 204, ""))[1])
}

func TestDebugOut_TheStatusCarriesNoColourWhenTheWriterIsAFile(t *testing.T) {
	require.NotContains(t, logOnce(t, http.MethodGet, "/x", nil, 500, ""), "\033[")
}

// The width verb sets a minimum, not a maximum, so the padding is only
// observable while the value is narrower than its column. A sub-millisecond
// latency renders wider than that - "164.375µs" is nine runes - and whether an
// unslept request lands there depends on the machine, so the latency is held
// above a millisecond, where the ladder truncates to ten microseconds and the
// value is always narrow enough for the column to do the padding.
func TestDebugOut_TheLatencyFieldIsPaddedToEight(t *testing.T) {
	line := captureStdout(t, func() {
		handler := httpx.Logger()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(12 * time.Millisecond)
			httpx.JSON(w, http.StatusOK, map[string]string{"ok": "yes"})
		}))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
	})
	field := logFields(t, line)[2]
	require.Equal(t, 10, utf8.RuneCountInString(field),
		"one space either side of an eight wide column, counted in runes because the "+
			"microsecond unit is multibyte: %q", field)
}

func TestDebugOut_TheLatencyCarriesADurationUnit(t *testing.T) {
	field := logFields(t, logOnce(t, http.MethodGet, "/x", nil, 200, ""))[2]
	require.Regexp(t, regexp.MustCompile(`[0-9.]+(ns|µs|ms|s)`), field)
}

func TestDebugOut_AMillisecondLatencyIsTruncatedToTenMicroseconds(t *testing.T) {
	line := captureStdout(t, func() {
		handler := httpx.Logger()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(12 * time.Millisecond)
			httpx.JSON(w, http.StatusOK, map[string]string{"ok": "yes"})
		}))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
	})
	field := strings.TrimSpace(logFields(t, line)[2])
	require.Regexp(t, regexp.MustCompile(`^\d+(\.\d{1,2})?ms$`), field,
		"a latency above a millisecond is truncated to ten microseconds, got %q", field)
}

func TestDebugOut_TheClientAddressFieldIsFifteenWide(t *testing.T) {
	field := logFields(t, logOnce(t, http.MethodGet, "/x", nil, 200, "127.0.0.1:54321"))[3]
	require.Equal(t, 17, len(field), "one space either side of a fifteen wide column: %q", field)
}

func TestDebugOut_TheClientAddressIsRightAligned(t *testing.T) {
	field := logFields(t, logOnce(t, http.MethodGet, "/x", nil, 200, "127.0.0.1:54321"))[3]
	require.True(t, strings.HasSuffix(field, "127.0.0.1 "), "got %q", field)
}

func TestDebugOut_TheSocketAddressLosesItsPort(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodGet, "/x", nil, 200, "192.168.1.7:9999"), "192.168.1.7")
	require.NotContains(t, logOnce(t, http.MethodGet, "/x", nil, 200, "192.168.1.7:9999"), ":9999")
}

func TestDebugOut_AForwardedForAddressWinsOverTheSocket(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", map[string]string{"X-Forwarded-For": "10.0.0.1"}, 200, "127.0.0.1:1")
	require.Contains(t, line, "10.0.0.1")
}

func TestDebugOut_ARealIPAddressIsUsedWhenForwardedForIsAbsent(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", map[string]string{"X-Real-IP": "10.0.0.2"}, 200, "127.0.0.1:1")
	require.Contains(t, line, "10.0.0.2")
}

func TestDebugOut_ForwardedForWinsOverRealIP(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", map[string]string{
		"X-Forwarded-For": "10.0.0.1",
		"X-Real-IP":       "10.0.0.2",
	}, 200, "127.0.0.1:1")
	require.Contains(t, line, "10.0.0.1")
	require.NotContains(t, line, "10.0.0.2")
}

func TestDebugOut_TheLeftmostForwardedHopIsReported(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", map[string]string{"X-Forwarded-For": "10.0.0.9, 10.0.0.8"}, 200, "127.0.0.1:1")
	require.Contains(t, line, "10.0.0.9", "every proxy is trusted, so the walk reaches the leftmost entry")
}

func TestDebugOut_AnUnparsableForwardedHopFallsBackToTheSocket(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", map[string]string{"X-Forwarded-For": "not-an-address"}, 200, "127.0.0.1:1")
	require.Contains(t, line, "127.0.0.1")
}

func TestDebugOut_AnEmptyForwardedHeaderFallsBackToTheSocket(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", map[string]string{"X-Forwarded-For": ""}, 200, "203.0.113.5:1")
	require.Contains(t, line, "203.0.113.5")
}

func TestDebugOut_TheMethodFieldIsSevenWideLeftJustified(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodGet, "/x", nil, 200, ""), "| GET      \"/x\"")
}

func TestDebugOut_APostIsPaddedOneLessThanAGet(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodPost, "/x", nil, 200, ""), "| POST     \"/x\"")
}

func TestDebugOut_APutIsPaddedLikeAGet(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodPut, "/x", nil, 200, ""), "| PUT      \"/x\"")
}

func TestDebugOut_ADeleteIsPaddedToTheColumnWidth(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodDelete, "/x", nil, 200, ""), "| DELETE   \"/x\"")
}

func TestDebugOut_AnOptionsFillsTheColumnExactly(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodOptions, "/x", nil, 200, ""), "| OPTIONS  \"/x\"")
}

func TestDebugOut_APatchIsPaddedTwo(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodPatch, "/x", nil, 200, ""), "| PATCH    \"/x\"")
}

func TestDebugOut_AHeadIsPaddedThree(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodHead, "/x", nil, 200, ""), "| HEAD     \"/x\"")
}

func TestDebugOut_ThePathIsQuoted(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodGet, "/api/user", nil, 200, ""), "\"/api/user\"")
}

func TestDebugOut_TheQueryStringIsAppendedToThePath(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodGet, "/api/user?page=2", nil, 200, ""), "\"/api/user?page=2\"")
}

func TestDebugOut_AnEmptyQueryStringAddsNoQuestionMark(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodGet, "/api/user", nil, 200, ""), "\"/api/user\"")
	require.NotContains(t, logOnce(t, http.MethodGet, "/api/user", nil, 200, ""), "?")
}

func TestDebugOut_ARepeatedQueryKeyIsLoggedVerbatim(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodGet, "/api/user?page=1&page=2", nil, 200, ""), "\"/api/user?page=1&page=2\"")
}

func TestDebugOut_AQuotedCharacterInThePathIsEscaped(t *testing.T) {
	require.Contains(t, logOnce(t, http.MethodGet, "/api/user?q=%22x%22", nil, 200, ""),
		`"/api/user?q=%22x%22"`)
}

func TestDebugOut_OneRequestWritesExactlyOneLine(t *testing.T) {
	line := logOnce(t, http.MethodGet, "/x", nil, 200, "")
	require.Equal(t, 1, strings.Count(line, "\n"))
}

// --- the startup banner and the route table ---

func TestDebugOut_TheBannerWarnsAboutTheAttachedMiddleware(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = httpx.NewServer() })
	require.Contains(t, out, "[GIN-debug] [WARNING] Creating an Engine instance with the Logger and Recovery middleware already attached.")
}

func TestDebugOut_TheBannerWarnsAboutDebugMode(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = httpx.NewServer() })
	require.Contains(t, out, `[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.`)
}

func TestDebugOut_TheBannerOffersBothWaysToChangeMode(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = httpx.NewServer() })
	require.Contains(t, out, " - using env:\texport GIN_MODE=release")
	require.Contains(t, out, " - using code:\tgin.SetMode(gin.ReleaseMode)")
}

func TestDebugOut_TheMiddlewareWarningComesFirst(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = httpx.NewServer() })
	require.Less(t, strings.Index(out, "already attached"), strings.Index(out, `"debug" mode`))
}

func TestDebugOut_EveryRouteRowCarriesTheDebugTag(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if strings.Contains(line, " --> ") {
			require.True(t, strings.HasPrefix(line, "[GIN-debug] "), "row %q", line)
		}
	}
}

func TestDebugOut_TheRouteMethodColumnIsSixWide(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "[GIN-debug] GET    /api/user ")
	require.Contains(t, out, "[GIN-debug] DELETE /api/user/:id ")
}

func TestDebugOut_TheRoutePathColumnIsTwentyFiveWide(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "GET    /api/user                 --> ")
}

func TestDebugOut_ALongRoutePathOverflowsItsColumn(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "POST   /api/auth/send-verification-email --> ",
		"a path wider than the column is not truncated and keeps a single separating space")
}

func TestDebugOut_ANamedParameterIsPrintedWithAColon(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "/api/user/:id")
	require.NotContains(t, out, "/api/user/{id}")
}

func TestDebugOut_TheStaticWildcardIsPrintedAsANamedCatchAll(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "/assets/*filepath")
	require.NotContains(t, out, "/assets/* ")
}

func TestDebugOut_TheRowNamesTheHandlerSymbol(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "modules/user/controller.UserController.GetAllUser-fm")
}

func TestDebugOut_AMethodValueCarriesTheBoundSuffix(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	for _, want := range []string{
		"UserController.Me-fm", "UserController.Update-fm", "UserController.Delete-fm",
		"AuthController.Register-fm", "AuthController.Login-fm",
	} {
		require.Contains(t, out, want)
	}
}

func TestDebugOut_AnUnguardedRouteReportsFourHandlers(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "UserController.GetAllUser-fm (4 handlers)")
}

func TestDebugOut_AGuardedRouteReportsOneHandlerMore(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "UserController.Me-fm (5 handlers)")
	require.Contains(t, out, "UserController.Update-fm (5 handlers)")
	require.Contains(t, out, "UserController.Delete-fm (5 handlers)")
}

func TestDebugOut_TheStaticRoutesAreUnguarded(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Contains(t, out, "GET    /assets/*filepath         --> ")
	require.Regexp(t, regexp.MustCompile(`HEAD   /assets/\*filepath.*\(4 handlers\)`), out)
}

func TestDebugOut_TheTableIsPrintedInRegistrationOrder(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Less(t, strings.Index(out, "GetAllUser-fm"), strings.Index(out, "UserController.Me-fm"))
	require.Less(t, strings.Index(out, "UserController.Delete-fm"), strings.Index(out, "AuthController.Register-fm"))
	require.Less(t, strings.Index(out, "AuthController.ResetPassword-fm"), strings.Index(out, "/assets/*filepath"))
}

func TestDebugOut_BothStaticMethodsShareOneHandlerSymbol(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Equal(t, 2, strings.Count(out, "httpx.Static.createStaticHandler.func1"))
}

func TestDebugOut_TheTableCarriesOneRowPerRegisteredRoute(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.Equal(t, 14, strings.Count(out, " --> "))
}

func TestDebugOut_EveryRowEndsWithItsHandlerCount(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if strings.Contains(line, " --> ") {
			require.Regexp(t, regexp.MustCompile(` \(\d+ handlers\)$`), line)
		}
	}
}

func TestDebugOut_TheHandlerSymbolFollowsTheArrowImmediately(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { _ = newTestRouter(t) })
	require.NotContains(t, out, " -->  ",
		"the path column is padded on its left, but exactly one space separates the arrow "+
			"from the symbol")
	require.Contains(t, out, "--> github.com/Caknoooo/")
}

func TestDebugOut_ReleaseModeSilencesTheTable(t *testing.T) {
	httpx.SetMode(httpx.ReleaseMode)
	t.Cleanup(func() { httpx.SetMode(httpx.TestMode) })
	require.Empty(t, captureStdout(t, func() { _ = newTestRouter(t) }))
}

func TestDebugOut_TestModeSilencesTheTable(t *testing.T) {
	httpx.SetMode(httpx.TestMode)
	require.Empty(t, captureStdout(t, func() { _ = newTestRouter(t) }))
}

func TestDebugOut_DebuggingIsReportedOnlyInDebugMode(t *testing.T) {
	debugMode(t)
	require.True(t, httpx.IsDebugging())
	httpx.SetMode(httpx.ReleaseMode)
	require.False(t, httpx.IsDebugging())
	httpx.SetMode(httpx.TestMode)
	require.False(t, httpx.IsDebugging())
}

func TestDebugOut_AnUnknownModeIsRefused(t *testing.T) {
	require.Panics(t, func() { httpx.SetMode("staging") })
	httpx.SetMode(httpx.TestMode)
}

// --- the listening notice ---

func TestDebugOut_TheListeningNoticeWarnsAboutTrustedProxies(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { httpx.DebugPrintListening(":8888") })
	require.Contains(t, out, "[GIN-debug] [WARNING] You trusted all proxies, this is NOT safe. We recommend you to set a value.")
}

func TestDebugOut_TheProxyWarningLinksTheUpstreamDocument(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { httpx.DebugPrintListening(":8888") })
	require.Contains(t, out, "Please check https://github.com/gin-gonic/gin/blob/master/docs/doc.md#dont-trust-all-proxies for details.")
}

func TestDebugOut_TheContinuationLineCarriesNoTag(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { httpx.DebugPrintListening(":8888") })
	require.Contains(t, out, "\nPlease check https://",
		"the second line of the warning is part of one format string, so it is not tagged")
}

func TestDebugOut_TheListeningNoticeNamesTheAddress(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { httpx.DebugPrintListening(":8888") })
	require.Contains(t, out, "[GIN-debug] Listening and serving HTTP on :8888\n")
}

func TestDebugOut_TheListeningNoticeComesAfterTheProxyWarning(t *testing.T) {
	debugMode(t)
	out := captureStdout(t, func() { httpx.DebugPrintListening(":8888") })
	require.Less(t, strings.Index(out, "You trusted all proxies"), strings.Index(out, "Listening and serving"))
}

func TestDebugOut_TheListeningNoticeIsSilentOutsideDebugMode(t *testing.T) {
	httpx.SetMode(httpx.ReleaseMode)
	t.Cleanup(func() { httpx.SetMode(httpx.TestMode) })
	require.Empty(t, captureStdout(t, func() { httpx.DebugPrintListening(":8888") }))
}
