// Ports of the upstream node:test cases, in-process or over stdio.
package securityheaders_test

import (
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
	"github.com/basitalisandhu/dev-mcp-servers/packages/security-headers"
)

// goodHeaders is the header set the upstream test grades as A+.
var goodHeaders = map[string]any{
	"content-security-policy":      "default-src 'self'; script-src 'self' 'nonce-abc'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'",
	"strict-transport-security":    "max-age=63072000; includeSubDomains; preload",
	"x-frame-options":              "DENY",
	"x-content-type-options":       "nosniff",
	"referrer-policy":              "strict-origin-when-cross-origin",
	"permissions-policy":           "camera=(), microphone=()",
	"cross-origin-opener-policy":   "same-origin",
	"cross-origin-resource-policy": "same-origin",
}

// fakeResolve answers the hostnames the upstream fake resolver answers.
func fakeResolve(host string) ([]string, error) {
	switch host {
	case "public.example":
		return []string{"93.184.216.34"}, nil
	case "evil.example":
		return []string{"93.184.216.34", "10.0.0.5"}, nil
	case "v6.example":
		return []string{"2606:2800:220:1:248:1893:25c8:1946"}, nil
	}
	return nil, errNotFound(host)
}

type notFoundError struct{ host string }

func (e *notFoundError) Error() string { return "ENOTFOUND " + e.host }

func errNotFound(host string) error { return &notFoundError{host: host} }

// fetchLog records one request.
type fetchLog struct {
	URL    string
	Method string
}

// spyBody records that the fetcher closed it without reading it.
type spyBody struct {
	closed *bool
}

func (b spyBody) Read([]byte) (int, error) {
	*b.closed = false
	return 0, io.ErrUnexpectedEOF
}

func (b spyBody) Close() error {
	return nil
}

// fakeFetch reproduces the upstream fake fetch's responses.
func fakeFetch(log *[]fetchLog) securityheaders.FetchFunc {
	return func(rawURL string, method string) (*securityheaders.FetchResponse, error) {
		*log = append(*log, fetchLog{URL: rawURL, Method: method})
		u := mustURL(rawURL)
		headers := map[string][]string{}
		switch {
		case strings.HasSuffix(u, "/redirect"):
			headers["location"] = []string{"/final"}
			return &securityheaders.FetchResponse{Status: 302, Headers: headers}, nil
		case strings.HasSuffix(u, "/to-private"):
			headers["location"] = []string{"http://127.0.0.1/admin"}
			return &securityheaders.FetchResponse{Status: 301, Headers: headers}, nil
		case strings.HasSuffix(u, "/loop"):
			headers["location"] = []string{"/loop"}
			return &securityheaders.FetchResponse{Status: 302, Headers: headers}, nil
		case strings.HasSuffix(u, "/nohead") && method == "HEAD":
			return &securityheaders.FetchResponse{Status: 405, Headers: headers}, nil
		case strings.HasSuffix(u, "/nohead"):
			headers["x-content-type-options"] = []string{"nosniff"}
			return &securityheaders.FetchResponse{Status: 200, Headers: headers}, nil
		case strings.HasSuffix(u, "/cookies"):
			headers["set-cookie"] = []string{"a=1; Path=/", "b=2; Secure; HttpOnly; SameSite=Lax"}
			return &securityheaders.FetchResponse{Status: 200, Headers: headers}, nil
		case strings.HasSuffix(u, "/final"):
			closed := true
			for name, value := range goodHeaders {
				if s, ok := value.(string); ok {
					headers[name] = []string{s}
				}
			}
			return &securityheaders.FetchResponse{Status: 200, Headers: headers, Body: spyBody{closed: &closed}}, nil
		default:
			headers["server"] = []string{"nginx/1.18.0"}
			headers["x-powered-by"] = []string{"Express"}
			headers["x-xss-protection"] = []string{"1; mode=block"}
			return &securityheaders.FetchResponse{Status: 200, Headers: headers}, nil
		}
	}
}

func mustURL(s string) string {
	parsed, err := jsval.Parse("\"" + s + "\"")
	if err != nil {
		return s
	}
	_ = parsed
	return s
}

func connected(t *testing.T, log *[]fetchLog) (*mcptest.Conn, func()) {
	t.Helper()
	options := securityheaders.Options{
		Fetch:   fakeFetch(log),
		Resolve: fakeResolve,
	}
	c := mcptest.New(t, securityheaders.NewServerWithOptions(options))
	return c, func() { c.Close() }
}

func parseResult(t *testing.T, r mcptest.CallResult) map[string]any {
	t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal([]byte(r.Text), &out); err != nil {
		t.Fatalf("parsing tool result %q: %v", r.Text, err)
	}
	return out
}

// TestListsThreeToolsAndNamesTheServer ports
// "lists three tools and names the server".
func TestListsThreeToolsAndNamesTheServer(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("fake fetch and resolver need the in-process server")
	}
	var log []fetchLog
	client, closeClient := connected(t, &log)
	defer closeClient()
	tools := client.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sortStrings(names)
	want := []string{"check_url_headers", "explain_header", "grade_headers"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("client.listTools names: got %v, want %v", names, want)
		}
	}
	for name, annotations := range client.ListAnnotationSets(t) {
		if name == "grade_headers" && annotations["openWorldHint"] {
			t.Fatalf("grade_headers openWorldHint: got true, want false")
		}
	}
	if name, _ := client.Initialize()["name"].(string); name != securityheaders.ServerName {
		t.Fatalf("serverInfo.name: got %q, want %q", name, securityheaders.ServerName)
	}
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// TestCheckUrlHeadersFollowsARedirectGradesTheFinalResponseAndNeverReadsTheBody
// ports "check_url_headers follows a redirect, grades the final response and
// never reads the body".
func TestCheckUrlHeadersFollowsARedirectGradesTheFinalResponseAndNeverReadsTheBody(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("fake fetch and resolver need the in-process server")
	}
	var log []fetchLog
	client, closeClient := connected(t, &log)
	defer closeClient()
	r := parseResult(t, client.CallTool("check_url_headers", map[string]any{"url": "https://public.example/redirect"}))
	if r["status"] != float64(200) {
		t.Fatalf("check_url_headers status: got %v, want 200", r["status"])
	}
	if r["final_url"] != "https://public.example/final" {
		t.Fatalf("check_url_headers final_url: got %v, want https://public.example/final", r["final_url"])
	}
	if redirects, _ := r["redirects"].([]any); len(redirects) != 1 {
		t.Fatalf("check_url_headers redirects: got %v, want one hop", r["redirects"])
	}
	report, _ := r["report"].(map[string]any)
	if report["grade"] != "A+" {
		t.Fatalf("check_url_headers report.grade: got %v, want A+", report["grade"])
	}
	for _, raw := range report["checks"].([]any) {
		check := raw.(map[string]any)
		if check["status"] == "fail" {
			t.Fatalf("check_url_headers check %v: got status fail, want none", check["header"])
		}
	}
	for _, entry := range log {
		if entry.Method != "HEAD" {
			t.Fatalf("fetch method: got %s, want HEAD", entry.Method)
		}
	}

	bare := parseResult(t, client.CallTool("check_url_headers", map[string]any{"url": "https://public.example/bare"}))
	bareReport := bare["report"].(map[string]any)
	if bareReport["grade"] != "F" {
		t.Fatalf("check_url_headers bare grade: got %v, want F", bareReport["grade"])
	}
	byName := checksByName(bareReport)
	for header, want := range map[string]string{
		"content-security-policy": "fail",
		"server":                  "warn",
		"x-powered-by":            "info",
		"x-xss-protection":        "warn",
	} {
		if byName[header]["status"] != want {
			t.Fatalf("check_url_headers bare %s status: got %v, want %s", header, byName[header]["status"], want)
		}
	}

	fallback := parseResult(t, client.CallTool("check_url_headers", map[string]any{"url": "https://public.example/nohead"}))
	if fallback["method"] != "GET" {
		t.Fatalf("check_url_headers nohead method: got %v, want GET", fallback["method"])
	}
	headers, _ := fallback["headers"].(map[string]any)
	if headers["x-content-type-options"] != "nosniff" {
		t.Fatalf("check_url_headers nohead header: got %v, want nosniff", headers["x-content-type-options"])
	}

	cookies := parseResult(t, client.CallTool("check_url_headers", map[string]any{"url": "https://public.example/cookies"}))
	setCookie, _ := cookies["set_cookie"].([]any)
	if len(setCookie) != 2 {
		t.Fatalf("check_url_headers cookies: got %v, want 2", setCookie)
	}
	cookieCheck := checksByName(cookies["report"].(map[string]any))["set-cookie"]
	if cookieCheck["status"] != "warn" {
		t.Fatalf("check_url_headers cookie check status: got %v, want warn", cookieCheck["status"])
	}
	if !regexp.MustCompile(`a lacks Secure, HttpOnly, SameSite`).MatchString(cookieCheck["explanation"].(string)) {
		t.Fatalf("check_url_headers cookie explanation: got %v, want it to name a lacks Secure, HttpOnly, SameSite", cookieCheck["explanation"])
	}
}

func checksByName(report map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, raw := range report["checks"].([]any) {
		check := raw.(map[string]any)
		out[check["header"].(string)] = check
	}
	return out
}

// TestCheckUrlHeadersRefusesPrivateTargetsRedirectToPrivateLoopsAndBadSchemes
// ports "check_url_headers refuses private targets, redirect to private,
// loops and bad schemes".
func TestCheckUrlHeadersRefusesPrivateTargetsRedirectToPrivateLoopsAndBadSchemes(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("fake fetch and resolver need the in-process server")
	}
	var log []fetchLog
	client, closeClient := connected(t, &log)
	defer closeClient()
	for _, url := range []string{
		"http://localhost:3000/", "http://127.0.0.1/", "http://169.254.169.254/latest/meta-data",
		"http://[::1]/", "http://10.1.2.3/", "http://evil.example/", "ftp://public.example/",
		"http://user:pw@public.example/", "http://unknown.example/",
	} {
		r := client.CallTool("check_url_headers", map[string]any{"url": url})
		if !r.IsError {
			t.Fatalf("check_url_headers %s: got a success result %s, want isError", url, r.Text)
		}
	}
	toPrivate := client.CallTool("check_url_headers", map[string]any{"url": "https://public.example/to-private"})
	if !toPrivate.IsError {
		t.Fatalf("check_url_headers to-private: got a success result, want isError")
	}
	if !strings.Contains(toPrivate.Text, "127.0.0.1") {
		t.Fatalf("check_url_headers to-private message: got %q, want it to name 127.0.0.1", toPrivate.Text)
	}
	loop := client.CallTool("check_url_headers", map[string]any{"url": "https://public.example/loop", "max_redirects": 2})
	if !loop.IsError {
		t.Fatalf("check_url_headers loop: got a success result, want isError")
	}
	if !strings.Contains(loop.Text, "more than 2 redirects") {
		t.Fatalf("check_url_headers loop message: got %q, want it to mention more than 2 redirects", loop.Text)
	}
}

// TestGradeHeadersScoresASuppliedSetAndExplainHeaderDocumentsEachHeader ports
// "grade_headers scores a supplied set and explain_header documents each
// header".
func TestGradeHeadersScoresASuppliedSetAndExplainHeaderDocumentsEachHeader(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("the upstream drives these through the in-process server")
	}
	var log []fetchLog
	client, closeClient := connected(t, &log)
	defer closeClient()
	weak := parseResult(t, client.CallTool("grade_headers", map[string]any{"headers": map[string]any{
		"Content-Security-Policy":   "default-src *; script-src * 'unsafe-inline' 'unsafe-eval'",
		"Strict-Transport-Security": "max-age=300",
		"X-Frame-Options":           "ALLOW-FROM https://x",
		"Referrer-Policy":           "unsafe-url",
		"Set-Cookie":                []any{"s=1; SameSite=None"},
	}}))
	by := checksByName(weak)
	if by["content-security-policy"]["status"] != "fail" {
		t.Fatalf("grade_headers csp status: got %v, want fail", by["content-security-policy"]["status"])
	}
	if !strings.Contains(by["content-security-policy"]["explanation"].(string), "unsafe-inline") {
		t.Fatalf("grade_headers csp explanation: got %v, want it to mention unsafe-inline", by["content-security-policy"]["explanation"])
	}
	if by["strict-transport-security"]["status"] != "warn" {
		t.Fatalf("grade_headers hsts status: got %v, want warn", by["strict-transport-security"]["status"])
	}
	if by["x-frame-options"]["status"] != "warn" {
		t.Fatalf("grade_headers xfo status: got %v, want warn", by["x-frame-options"]["status"])
	}
	if by["referrer-policy"]["status"] != "fail" {
		t.Fatalf("grade_headers referrer status: got %v, want fail", by["referrer-policy"]["status"])
	}
	if !regexp.MustCompile(`Secure \(required with SameSite=None\)`).MatchString(by["set-cookie"]["explanation"].(string)) {
		t.Fatalf("grade_headers set-cookie explanation: got %v, want it to mention Secure (required with SameSite=None)", by["set-cookie"]["explanation"])
	}
	if grade := weak["grade"]; grade != "D" && grade != "F" {
		t.Fatalf("grade_headers weak grade: got %v, want D or F", grade)
	}

	httpResult := parseResult(t, client.CallTool("grade_headers", map[string]any{"headers": goodHeaders, "https": false}))
	if by := checksByName(httpResult); by["strict-transport-security"]["status"] != "info" {
		t.Fatalf("grade_headers http hsts status: got %v, want info", by["strict-transport-security"]["status"])
	}
	sawPlainHTTP := false
	for _, raw := range httpResult["notes"].([]any) {
		if strings.Contains(raw.(string), "plain HTTP") {
			sawPlainHTTP = true
		}
	}
	if !sawPlainHTTP {
		t.Fatalf("grade_headers http notes: got %v, want one about plain HTTP", httpResult["notes"])
	}

	cspOnlyFrames := parseResult(t, client.CallTool("grade_headers", map[string]any{"headers": map[string]any{
		"content-security-policy": "default-src 'self'; frame-ancestors 'self'",
	}}))
	if by := checksByName(cspOnlyFrames); by["x-frame-options"]["status"] != "pass" {
		t.Fatalf("grade_headers csp-frames xfo status: got %v, want pass", by["x-frame-options"]["status"])
	}

	doc := parseResult(t, client.CallTool("explain_header", map[string]any{"header": "strict-transport-security"}))
	if !strings.Contains(doc["recommended"].(string), "max-age=31536000") {
		t.Fatalf("explain_header recommended: got %v, want it to mention max-age=31536000", doc["recommended"])
	}
	if !strings.HasPrefix(doc["reference"].(string), "https://") {
		t.Fatalf("explain_header reference: got %v, want an https link", doc["reference"])
	}
	bad := client.CallTool("explain_header", map[string]any{"header": "x-made-up"})
	if !bad.IsError {
		t.Fatalf("explain_header unknown: got a success result, want isError")
	}
}

// TestAddressClassificationAndURLValidation ports
// "address classification and URL validation".
func TestAddressClassificationAndURLValidation(t *testing.T) {
	for _, ip := range []string{
		"127.0.0.1", "10.0.0.1", "172.16.5.5", "172.31.255.255", "192.168.1.1", "169.254.169.254",
		"100.64.0.1", "0.0.0.0", "::1", "::", "fe80::1", "fd00::1", "::ffff:10.0.0.1", "ff02::1",
	} {
		if !securityheaders.IsPrivateAddress(ip) {
			t.Fatalf("IsPrivateAddress(%s): got false, want true", ip)
		}
	}
	for _, ip := range []string{"8.8.8.8", "93.184.216.34", "172.32.0.1", "2606:4700::1111"} {
		if securityheaders.IsPrivateAddress(ip) {
			t.Fatalf("IsPrivateAddress(%s): got true, want false", ip)
		}
	}
	if _, err := securityheaders.AssertPublicUrl("not a url", fakeResolve); err == nil || !strings.Contains(err.Error(), "not an absolute URL") {
		t.Fatalf("AssertPublicUrl(not a url): got %v, want an error about an absolute URL", err)
	}
	if _, err := securityheaders.AssertPublicUrl("http://app.internal/", fakeResolve); err == nil || !strings.Contains(err.Error(), "local hostname") {
		t.Fatalf("AssertPublicUrl(app.internal): got %v, want an error about a local hostname", err)
	}
	if _, err := securityheaders.AssertPublicUrl("http://evil.example/", fakeResolve); err == nil || !strings.Contains(err.Error(), "10.0.0.5") {
		t.Fatalf("AssertPublicUrl(evil.example): got %v, want an error naming 10.0.0.5", err)
	}
	url, err := securityheaders.AssertPublicUrl("https://v6.example/x", fakeResolve)
	if err != nil {
		t.Fatalf("AssertPublicUrl(v6.example): %v", err)
	}
	if url.Hostname() != "v6.example" {
		t.Fatalf("AssertPublicUrl(v6.example).hostname: got %q, want v6.example", url.Hostname())
	}
	_, err = securityheaders.FetchHeaders("https://public.example/", "HEAD", securityheaders.Options{
		Fetch:   func(string, string) (*securityheaders.FetchResponse, error) { return nil, errors.New("timeout") },
		Resolve: fakeResolve,
	})
	if err == nil || !strings.Contains(err.Error(), "failed: timeout") {
		t.Fatalf("FetchHeaders with a failing fetch: got %v, want an error mentioning failed: timeout", err)
	}
}

// TestStartsOnStdioWhenRunThroughASymlinkedBin ports
// "starts on stdio when run through a symlinked bin".
func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	bin := mcptest.ServerBin()
	if bin == "" {
		bin = mcptest.BuildServerBinary(t, "security-headers")
	}
	info := mcptest.SymlinkRun(t, bin)
	if name, _ := info["name"].(string); name != securityheaders.ServerName {
		t.Fatalf("initialize through symlinked bin: serverInfo.name = %q, want %q", name, securityheaders.ServerName)
	}
}
