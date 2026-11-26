package securityheaders

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

// goodHeaders is the well-configured header set the ported cases grade.
var goodHeaders = []jsval.Pair{
	jsval.P("content-security-policy", jsval.S("default-src 'self'; script-src 'self' 'nonce-abc'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")),
	jsval.P("strict-transport-security", jsval.S("max-age=63072000; includeSubDomains; preload")),
	jsval.P("x-frame-options", jsval.S("DENY")),
	jsval.P("x-content-type-options", jsval.S("nosniff")),
	jsval.P("referrer-policy", jsval.S("strict-origin-when-cross-origin")),
	jsval.P("permissions-policy", jsval.S("camera=(), microphone=()")),
	jsval.P("cross-origin-opener-policy", jsval.S("same-origin")),
	jsval.P("cross-origin-resource-policy", jsval.S("same-origin")),
}

// resolveFake answers the host names the ported cases use.
func resolveFake(host string) ([]string, error) {
	switch host {
	case "public.example":
		return []string{"93.184.216.34"}, nil
	case "evil.example":
		return []string{"93.184.216.34", "10.0.0.5"}, nil
	case "v6.example":
		return []string{"2606:2800:220:1:248:1893:25c8:1946"}, nil
	}
	return nil, fmt.Errorf("ENOTFOUND")
}

type loggedRequest struct {
	URL    string
	Method string
}

// fetchFake answers the paths the ported cases request and records every call.
func fetchFake(log *[]loggedRequest) func(FetchRequest) (*FetchResponse, error) {
	return func(req FetchRequest) (*FetchResponse, error) {
		if log != nil {
			*log = append(*log, loggedRequest{URL: req.URL, Method: req.Method})
		}
		path := req.URL
		if idx := strings.Index(path[strings.Index(path, "//")+2:], "/"); idx >= 0 {
			path = path[strings.Index(path, "//")+2+idx:]
		}
		switch {
		case path == "/redirect":
			return &FetchResponse{Status: 302, Headers: []HeaderField{{Name: "location", Value: "/final"}}}, nil
		case path == "/to-private":
			return &FetchResponse{Status: 301, Headers: []HeaderField{{Name: "location", Value: "http://127.0.0.1/admin"}}}, nil
		case path == "/loop":
			return &FetchResponse{Status: 302, Headers: []HeaderField{{Name: "location", Value: "/loop"}}}, nil
		case path == "/nohead" && req.Method == "HEAD":
			return &FetchResponse{Status: 405}, nil
		case path == "/nohead":
			return &FetchResponse{Status: 200, Headers: []HeaderField{{Name: "x-content-type-options", Value: "nosniff"}}}, nil
		case path == "/cookies":
			return &FetchResponse{Status: 200, SetCookie: []string{"a=1; Path=/", "b=2; Secure; HttpOnly; SameSite=Lax"}}, nil
		case path == "/final":
			fields := []HeaderField{}
			for _, pair := range goodHeaders {
				fields = append(fields, HeaderField{Name: pair.Key, Value: pair.Value.Str()})
			}
			sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
			return &FetchResponse{Status: 200, Headers: fields}, nil
		}
		return &FetchResponse{Status: 200, Headers: []HeaderField{
			{Name: "server", Value: "nginx/1.18.0"},
			{Name: "x-powered-by", Value: "Express"},
			{Name: "x-xss-protection", Value: "1; mode=block"},
		}}, nil
	}
}

func fakeOptions(log *[]loggedRequest) Options {
	return Options{Fetch: fetchFake(log), Resolve: resolveFake}
}

func TestListsThreeToolsAndNamesTheServer(t *testing.T) {
	c := mcptest.Connect(t, NewServer(fakeOptions(nil)))
	tools := c.ListTools()
	names := []string{}
	for _, tool := range tools {
		names = append(names, tool.Name)
		if tool.Name == "grade_headers" {
			mcptest.Equal(t, "tools/list grade_headers annotations.openWorldHint", tool.Annotations.Get("openWorldHint").Bool(), false)
		}
	}
	sort.Strings(names)
	mcptest.EqualSlice(t, "tools/list names sorted", names, []string{"check_url_headers", "explain_header", "grade_headers"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestCheckUrlHeadersFollowsARedirectGradesTheFinalResponseAndNeverReadsTheBody(t *testing.T) {
	mcptest.RequireInProcess(t)
	var log []loggedRequest
	c := mcptest.Connect(t, NewServer(fakeOptions(&log)))
	r := c.CallJSON("check_url_headers", args(jsval.P("url", jsval.S("https://public.example/redirect"))))
	mcptest.Equal(t, "check_url_headers status", int(r.Get("status").Num()), 200)
	mcptest.Equal(t, "check_url_headers final_url", r.Get("final_url").Str(), "https://public.example/final")
	mcptest.Equal(t, "check_url_headers redirect count", len(r.Get("redirects").Items()), 1)
	mcptest.Equal(t, "check_url_headers report.grade", r.Get("report").Get("grade").Str(), "A+")
	mcptest.NoneMatch(t, "check_url_headers report check statuses", mcptest.FieldOf(r.Get("report").Get("checks"), "status"), "^fail$")
	for _, entry := range log {
		mcptest.Equal(t, "the fetched method", entry.Method, "HEAD")
	}

	bare := c.CallJSON("check_url_headers", args(jsval.P("url", jsval.S("https://public.example/bare"))))
	mcptest.Equal(t, "check_url_headers report.grade for a bare response", bare.Get("report").Get("grade").Str(), "F")
	byName := map[string]jsval.Value{}
	for _, check := range bare.Get("report").Get("checks").Items() {
		byName[check.Get("header").Str()] = check
	}
	mcptest.Equal(t, "check_url_headers content-security-policy status", byName["content-security-policy"].Get("status").Str(), "fail")
	mcptest.Equal(t, "check_url_headers server status", byName["server"].Get("status").Str(), "warn")
	mcptest.Equal(t, "check_url_headers x-powered-by status", byName["x-powered-by"].Get("status").Str(), "info")
	mcptest.Equal(t, "check_url_headers x-xss-protection status", byName["x-xss-protection"].Get("status").Str(), "warn")

	fallback := c.CallJSON("check_url_headers", args(jsval.P("url", jsval.S("https://public.example/nohead"))))
	mcptest.Equal(t, "check_url_headers method after a 405", fallback.Get("method").Str(), "GET")
	mcptest.Equal(t, "check_url_headers headers.x-content-type-options", fallback.Get("headers").Get("x-content-type-options").Str(), "nosniff")

	cookies := c.CallJSON("check_url_headers", args(jsval.P("url", jsval.S("https://public.example/cookies"))))
	mcptest.Equal(t, "check_url_headers set_cookie count", len(cookies.Get("set_cookie").Items()), 2)
	var cookieCheck jsval.Value
	for _, check := range cookies.Get("report").Get("checks").Items() {
		if check.Get("header").Str() == "set-cookie" {
			cookieCheck = check
		}
	}
	mcptest.Equal(t, "check_url_headers set-cookie status", cookieCheck.Get("status").Str(), "warn")
	mcptest.Match(t, "check_url_headers set-cookie explanation", cookieCheck.Get("explanation").Str(), "a lacks Secure, HttpOnly, SameSite")
}

func TestCheckUrlHeadersRefusesPrivateTargetsRedirectToPrivateLoopsAndBadSchemes(t *testing.T) {
	mcptest.RequireInProcess(t)
	c := mcptest.Connect(t, NewServer(fakeOptions(nil)))
	for _, url := range []string{"http://localhost:3000/", "http://127.0.0.1/", "http://169.254.169.254/latest/meta-data",
		"http://[::1]/", "http://10.1.2.3/", "http://evil.example/", "ftp://public.example/",
		"http://user:pw@public.example/", "http://unknown.example/"} {
		r := c.Call("check_url_headers", args(jsval.P("url", jsval.S(url))))
		mcptest.True(t, "check_url_headers "+url+" isError", r.IsError)
	}
	toPrivate := c.Call("check_url_headers", args(jsval.P("url", jsval.S("https://public.example/to-private"))))
	mcptest.True(t, "check_url_headers redirect to a private address isError", toPrivate.IsError)
	mcptest.Match(t, "check_url_headers redirect to a private address message", toPrivate.Text, `127\.0\.0\.1`)
	loop := c.Call("check_url_headers", args(
		jsval.P("url", jsval.S("https://public.example/loop")),
		jsval.P("max_redirects", jsval.I(2)),
	))
	mcptest.True(t, "check_url_headers redirect loop isError", loop.IsError)
	mcptest.Match(t, "check_url_headers redirect loop message", loop.Text, "more than 2 redirects")
}

func TestGradeHeadersScoresASuppliedSetAndExplainHeaderDocumentsEachHeader(t *testing.T) {
	c := mcptest.Connect(t, NewServer(fakeOptions(nil)))
	weak := c.CallJSON("grade_headers", args(jsval.P("headers", jsval.O(
		jsval.P("Content-Security-Policy", jsval.S("default-src *; script-src * 'unsafe-inline' 'unsafe-eval'")),
		jsval.P("Strict-Transport-Security", jsval.S("max-age=300")),
		jsval.P("X-Frame-Options", jsval.S("ALLOW-FROM https://x")),
		jsval.P("Referrer-Policy", jsval.S("unsafe-url")),
		jsval.P("Set-Cookie", jsval.A(jsval.S("s=1; SameSite=None"))),
	))))
	by := map[string]jsval.Value{}
	for _, check := range weak.Get("checks").Items() {
		by[check.Get("header").Str()] = check
	}
	mcptest.Equal(t, "grade_headers content-security-policy status", by["content-security-policy"].Get("status").Str(), "fail")
	mcptest.Match(t, "grade_headers content-security-policy explanation", by["content-security-policy"].Get("explanation").Str(), "unsafe-inline")
	mcptest.Equal(t, "grade_headers strict-transport-security status", by["strict-transport-security"].Get("status").Str(), "warn")
	mcptest.Equal(t, "grade_headers x-frame-options status", by["x-frame-options"].Get("status").Str(), "warn")
	mcptest.Equal(t, "grade_headers referrer-policy status", by["referrer-policy"].Get("status").Str(), "fail")
	mcptest.Match(t, "grade_headers set-cookie explanation", by["set-cookie"].Get("explanation").Str(), `Secure \(required with SameSite=None\)`)
	mcptest.AnyMatch(t, "grade_headers grade", []string{weak.Get("grade").Str()}, "^[DF]$")

	http := c.CallJSON("grade_headers", args(
		jsval.P("headers", jsval.O(goodHeaders...)),
		jsval.P("https", jsval.B(false)),
	))
	for _, check := range http.Get("checks").Items() {
		if check.Get("header").Str() == "strict-transport-security" {
			mcptest.Equal(t, "grade_headers strict-transport-security status over plain HTTP", check.Get("status").Str(), "info")
		}
	}
	mcptest.AnyMatch(t, "grade_headers notes over plain HTTP", mcptest.StringsOf(http.Get("notes")), "plain HTTP")

	cspOnlyFrames := c.CallJSON("grade_headers", args(jsval.P("headers", jsval.O(
		jsval.P("content-security-policy", jsval.S("default-src 'self'; frame-ancestors 'self'")),
	))))
	for _, check := range cspOnlyFrames.Get("checks").Items() {
		if check.Get("header").Str() == "x-frame-options" {
			mcptest.Equal(t, "grade_headers x-frame-options status with CSP frame-ancestors", check.Get("status").Str(), "pass")
		}
	}

	doc := c.CallJSON("explain_header", args(jsval.P("header", jsval.S("strict-transport-security"))))
	mcptest.Match(t, "explain_header recommended", doc.Get("recommended").Str(), "max-age=31536000")
	mcptest.Match(t, "explain_header reference", doc.Get("reference").Str(), `^https://`)
	bad := c.Call("explain_header", args(jsval.P("header", jsval.S("x-made-up"))))
	mcptest.True(t, `explain_header "x-made-up" isError`, bad.IsError)
}

func TestAddressClassificationAndURLValidation(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "10.0.0.1", "172.16.5.5", "172.31.255.255", "192.168.1.1", "169.254.169.254",
		"100.64.0.1", "0.0.0.0", "::1", "::", "fe80::1", "fd00::1", "::ffff:10.0.0.1", "ff02::1"} {
		mcptest.Equal(t, "IsPrivateAddress("+ip+")", IsPrivateAddress(ip), true)
	}
	for _, ip := range []string{"8.8.8.8", "93.184.216.34", "172.32.0.1", "2606:4700::1111"} {
		mcptest.Equal(t, "IsPrivateAddress("+ip+")", IsPrivateAddress(ip), false)
	}
	for _, tc := range [][2]string{
		{"not a url", "not an absolute URL"},
		{"http://app.internal/", "local hostname"},
		{"http://evil.example/", `10\.0\.0\.5`},
	} {
		if _, err := AssertPublicURL(tc[0], resolveFake); err == nil {
			t.Errorf("AssertPublicURL(%q) returned no error, want one matching %q", tc[0], tc[1])
		} else {
			mcptest.Match(t, "AssertPublicURL("+tc[0]+")", err.Error(), tc[1])
		}
	}
	ok, err := AssertPublicURL("https://v6.example/x", resolveFake)
	if err != nil {
		t.Fatalf(`AssertPublicURL("https://v6.example/x") returned error %v, want the URL`, err)
	}
	mcptest.Equal(t, "AssertPublicURL hostname", ok.Hostname(), "v6.example")

	failing := Options{Resolve: resolveFake, Fetch: func(FetchRequest) (*FetchResponse, error) {
		return nil, fmt.Errorf("timeout")
	}}
	if _, err := FetchHeaders("https://public.example/", "HEAD", failing); err == nil {
		t.Errorf("FetchHeaders with a failing transport returned no error, want one matching \"failed: timeout\"")
	} else {
		mcptest.Match(t, "FetchHeaders transport error", err.Error(), "failed: timeout")
	}
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-security-headers"))
	if err != nil {
		t.Fatalf("resolving the server binary path failed: %v", err)
	}
	link := filepath.Join(t.TempDir(), "server-bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatalf("symlinking %s to %s failed: %v", bin, link, err)
	}
	c := mcptest.ConnectVia(t, link)
	mcptest.Equal(t, "initialize serverInfo.name through a symlink", c.ServerName(), ServerName)
	mcptest.True(t, "tools/list through a symlink returns tools", len(c.ListTools()) > 0)
}
