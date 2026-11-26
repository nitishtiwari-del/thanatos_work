package main

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/benjaminbear/docker-ddns-server/dyndns/handler"
	"github.com/benjaminbear/docker-ddns-server/dyndns/model"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// newTestHandler creates a handler with its own test database and admin rights.
func newTestHandler(t *testing.T) *handler.Handler {
	t.Helper()

	gin.SetMode(gin.TestMode)

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("Expected no error on opening the test database but got %v", err)
	}
	if err := db.AutoMigrate(&model.Host{}, &model.CName{}, &model.Log{}); err != nil {
		t.Fatalf("Expected no error on migrating the test database but got %v", err)
	}

	return &handler.Handler{
		DB:        db,
		AuthAdmin: true,
		Title:     "Test Title",
		Config:    handler.Envs{Domains: []string{"example.com"}},
	}
}

// serveRequest sends a request against the router and returns the response.
func serveRequest(t *testing.T, router http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()

	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	return resp
}

// get performs a get request against the router.
func get(t *testing.T, router http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()

	return serveRequest(t, router, httptest.NewRequest(http.MethodGet, target, nil))
}

// postForm performs a post request with form data against the router.
func postForm(t *testing.T, router http.Handler, target string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return serveRequest(t, router, req)
}

// basicAuthRequest creates a request with the authorization header of the given credentials.
func basicAuthRequest(method, target, username, password string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(username+":"+password)))

	return req
}

func TestRouterPingAnswersOK(t *testing.T) {
	router := setupRouter(newTestHandler(t), false)

	resp := get(t, router, "/ping")

	if resp.Code != http.StatusOK {
		t.Fatalf("Expected GET /ping to answer %d but got %d", http.StatusOK, resp.Code)
	}
	if resp.Body.String() != `{"message":"OK"}` {
		t.Fatalf("Expected GET /ping to answer %s but got %s", `{"message":"OK"}`, resp.Body.String())
	}
	if contentType := resp.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("Expected GET /ping to answer application/json but got %s", contentType)
	}
}

func TestRouterRedirectsRootToAdmin(t *testing.T) {
	router := setupRouter(newTestHandler(t), false)

	resp := get(t, router, "/")

	if resp.Code != http.StatusMovedPermanently {
		t.Fatalf("Expected GET / to answer %d but got %d", http.StatusMovedPermanently, resp.Code)
	}
	if location := resp.Header().Get("Location"); location != "./admin/" {
		t.Fatalf("Expected GET / to redirect to ./admin/ but got %s", location)
	}
	if resp.Body.String() != "" {
		t.Fatalf("Expected GET / to answer no body but got %s", resp.Body.String())
	}
}

func TestRouterRedirectsUnknownRoutesToAdmin(t *testing.T) {
	router := setupRouter(newTestHandler(t), false)

	for _, target := range []string{"/some/unknown/route", "/nic", "/v2"} {
		resp := get(t, router, target)

		if resp.Code != http.StatusMovedPermanently {
			t.Fatalf("Expected GET %s to answer %d but got %d", target, http.StatusMovedPermanently, resp.Code)
		}
		if location := resp.Header().Get("Location"); location != "./admin/" {
			t.Fatalf("Expected GET %s to redirect to ./admin/ but got %s", target, location)
		}
		if resp.Body.String() != "" {
			t.Fatalf("Expected GET %s to answer no body but got %s", target, resp.Body.String())
		}
	}
}

func TestRouterRedirectsTrailingSlashToRoute(t *testing.T) {
	router := setupRouter(newTestHandler(t), false)

	expected := map[string]string{
		"/admin":        "/admin/",
		"/admin/hosts/": "/admin/hosts",
		"/update/":      "/update",
	}

	for target, location := range expected {
		resp := get(t, router, target)

		if resp.Code != http.StatusMovedPermanently {
			t.Fatalf("Expected GET %s to answer %d but got %d", target, http.StatusMovedPermanently, resp.Code)
		}
		if actual := resp.Header().Get("Location"); actual != location {
			t.Fatalf("Expected GET %s to redirect to %s but got %s", target, location, actual)
		}
		if !strings.Contains(resp.Body.String(), "Moved Permanently") {
			t.Fatalf("Expected GET %s to answer the redirect body but got %s", target, resp.Body.String())
		}
	}
}

func TestRouterServesStaticFiles(t *testing.T) {
	router := setupRouter(newTestHandler(t), false)

	resp := get(t, router, "/static/css/narrow-jumbotron.css")
	if resp.Code != http.StatusOK {
		t.Fatalf("Expected GET /static/css/narrow-jumbotron.css to answer %d but got %d", http.StatusOK, resp.Code)
	}

	for _, target := range []string{"/static/", "/static/css/"} {
		resp := get(t, router, target)

		if resp.Code != http.StatusNotFound {
			t.Fatalf("Expected GET %s to answer %d but got %d", target, http.StatusNotFound, resp.Code)
		}
	}

	resp = get(t, router, "/static/css")
	if resp.Code != http.StatusMovedPermanently {
		t.Fatalf("Expected GET /static/css to answer %d but got %d", http.StatusMovedPermanently, resp.Code)
	}
	if location := resp.Header().Get("Location"); location != "css/" {
		t.Fatalf("Expected GET /static/css to redirect to css/ but got %s", location)
	}

	resp = get(t, router, "/static/css/doesnotexist.css")
	if resp.Code != http.StatusMovedPermanently {
		t.Fatalf("Expected GET /static/css/doesnotexist.css to answer %d but got %d", http.StatusMovedPermanently, resp.Code)
	}
	if location := resp.Header().Get("Location"); location != "./admin/" {
		t.Fatalf("Expected GET /static/css/doesnotexist.css to redirect to ./admin/ but got %s", location)
	}
}

func TestRouterRendersAdminPages(t *testing.T) {
	h := newTestHandler(t)
	router := setupRouter(h, false)

	for _, target := range []string{
		"/admin/",
		"/admin/hosts",
		"/admin/hosts/add",
		"/admin/cnames",
		"/admin/cnames/add",
		"/admin/logs",
		"/admin/logs/host/1",
	} {
		resp := get(t, router, target)

		if resp.Code != http.StatusOK {
			t.Fatalf("Expected GET %s to answer %d but got %d", target, http.StatusOK, resp.Code)
		}
		if body := resp.Body.String(); !strings.Contains(body, "<!DOCTYPE html>") || !strings.Contains(body, h.Title) {
			t.Fatalf("Expected GET %s to render the master layout but got %s", target, body)
		}
	}
}

func TestRouterRedirectsLogout(t *testing.T) {
	h := newTestHandler(t)
	router := setupRouter(h, false)

	resp := get(t, router, "/admin/logout")
	if resp.Code != http.StatusFound {
		t.Fatalf("Expected GET /admin/logout to answer %d but got %d", http.StatusFound, resp.Code)
	}
	if location := resp.Header().Get("Location"); location != "../" {
		t.Fatalf("Expected GET /admin/logout to redirect to ../ but got %s", location)
	}

	h.LogoutUrl = "https://example.com/logout"
	resp = get(t, router, "/admin/logout")
	if resp.Code != http.StatusFound {
		t.Fatalf("Expected GET /admin/logout to answer %d but got %d", http.StatusFound, resp.Code)
	}
	if location := resp.Header().Get("Location"); location != h.LogoutUrl {
		t.Fatalf("Expected GET /admin/logout to redirect to %s but got %s", h.LogoutUrl, location)
	}
}

func TestRouterAnswersUnauthorizedIfAdminRightsMissing(t *testing.T) {
	h := newTestHandler(t)
	h.AuthAdmin = false
	router := setupRouter(h, false)

	resp := get(t, router, "/admin/hosts")

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("Expected GET /admin/hosts to answer %d but got %d", http.StatusUnauthorized, resp.Code)
	}
	if resp.Body.String() != `{"message":"`+handler.UNAUTHORIZED+`"}` {
		t.Fatalf("Expected GET /admin/hosts to answer the unauthorized message but got %s", resp.Body.String())
	}
}

func TestRouterChallengesAdminWithoutCredentials(t *testing.T) {
	h := newTestHandler(t)
	h.Config.AdminLogin = "admin:password"
	h.AuthAdmin = false
	router := setupRouter(h, true)

	invalidBase64 := httptest.NewRequest(http.MethodGet, "/admin/hosts", nil)
	invalidBase64.Header.Set("Authorization", "Basic !!!not-base64!!!")
	noSeparator := httptest.NewRequest(http.MethodGet, "/admin/hosts", nil)
	noSeparator.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("userpassword")))

	requests := []*http.Request{
		httptest.NewRequest(http.MethodGet, "/admin/hosts", nil),
		basicAuthRequest(http.MethodGet, "/admin/hosts", "admin", "wrong"),
		basicAuthRequest(http.MethodGet, "/admin/hosts", "unknown", "password"),
		invalidBase64,
		noSeparator,
	}

	for _, req := range requests {
		resp := serveRequest(t, router, req)

		if resp.Code != http.StatusUnauthorized {
			t.Fatalf("Expected GET /admin/hosts without valid credentials to answer %d but got %d", http.StatusUnauthorized, resp.Code)
		}
		if challenge := resp.Header().Get("WWW-Authenticate"); challenge != `Basic realm="Restricted"` {
			t.Fatalf("Expected GET /admin/hosts to answer the basic auth challenge but got %s", challenge)
		}
		if resp.Body.String() != "" {
			t.Fatalf("Expected GET /admin/hosts without valid credentials to answer no body but got %s", resp.Body.String())
		}
		if h.AuthAdmin {
			t.Fatalf("Expected the admin rights not to be granted on invalid credentials")
		}
	}
}

func TestRouterAcceptsAdminCredentialsCaseInsensitively(t *testing.T) {
	h := newTestHandler(t)
	h.Config.AdminLogin = "admin:password"
	h.AuthAdmin = false
	router := setupRouter(h, true)

	req := httptest.NewRequest(http.MethodGet, "/admin/hosts", nil)
	req.Header.Set("Authorization", "basic "+base64.StdEncoding.EncodeToString([]byte("admin:password")))
	resp := serveRequest(t, router, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("Expected GET /admin/hosts with a lowercase scheme to answer %d but got %d", http.StatusOK, resp.Code)
	}
	if !h.AuthAdmin {
		t.Fatalf("Expected the admin rights to be granted on valid credentials")
	}
}

func TestRouterChallengesUpdateWithoutCredentials(t *testing.T) {
	h := newTestHandler(t)
	router := setupRouter(h, true)

	for _, target := range []string{"/update", "/nic/update", "/v2/update", "/v3/update"} {
		resp := get(t, router, target)

		if resp.Code != http.StatusUnauthorized {
			t.Fatalf("Expected GET %s without credentials to answer %d but got %d", target, http.StatusUnauthorized, resp.Code)
		}
		if challenge := resp.Header().Get("WWW-Authenticate"); challenge != `Basic realm="Restricted"` {
			t.Fatalf("Expected GET %s to answer the basic auth challenge but got %s", target, challenge)
		}
		if resp.Body.String() != "" {
			t.Fatalf("Expected GET %s without credentials to answer no body but got %s", target, resp.Body.String())
		}
	}
}

func TestRouterUpdateRejectsUnknownHosts(t *testing.T) {
	h := newTestHandler(t)
	router := setupRouter(h, true)

	for _, target := range []string{"/update", "/nic/update", "/v2/update", "/v3/update"} {
		req := basicAuthRequest(http.MethodGet, target+"?hostname=sub.example.com", "user", "password")
		resp := serveRequest(t, router, req)

		if resp.Code != http.StatusUnauthorized {
			t.Fatalf("Expected GET %s with an unknown host to answer %d but got %d", target, http.StatusUnauthorized, resp.Code)
		}
	}
}

func TestRouterUpdateRejectsHostnamesWithoutDomain(t *testing.T) {
	h := newTestHandler(t)
	router := setupRouter(h, true)

	req := basicAuthRequest(http.MethodGet, "/update?hostname=sub", "user", "password")
	resp := serveRequest(t, router, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("Expected GET /update with a hostname without domain to answer %d but got %d", http.StatusUnauthorized, resp.Code)
	}
}

func TestRouterUpdateWritesLogEntries(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "sub", Domain: "example.com", Ttl: 3600, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Expected no error on creating the test host but got %v", err)
	}
	router := setupRouter(h, true)

	req := basicAuthRequest(http.MethodGet, "/update?hostname=sub.example.com&myip=no-ip", "user", "password")
	req.Header.Set("User-Agent", "test-agent/1.0 rest-of-agent")
	req.RemoteAddr = "no-host:1234"
	resp := serveRequest(t, router, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("Expected GET /update with an invalid ip to answer %d but got %d", http.StatusBadRequest, resp.Code)
	}
	if body := resp.Body.String(); body != "badrequest\n" {
		t.Fatalf("Expected GET /update with an invalid ip to answer badrequest but got %s", body)
	}

	logs := new([]model.Log)
	if err := h.DB.Find(logs).Error; err != nil {
		t.Fatalf("Expected no error on fetching the log entries but got %v", err)
	}
	if len(*logs) != 1 {
		t.Fatalf("Expected one log entry but got %d", len(*logs))
	}
	entry := (*logs)[0]
	if entry.HostID != host.ID {
		t.Fatalf("Expected the log entry of host %d but got %d", host.ID, entry.HostID)
	}
	if entry.Message != "Bad Request: Sent IP is invalid" {
		t.Fatalf("Expected the log entry of the invalid ip but got %s", entry.Message)
	}
	if entry.UserAgent != "test-agent/1.0" {
		t.Fatalf("Expected the shrunk user agent but got %s", entry.UserAgent)
	}
}

// The hostname has to match the authenticated host, so the notfqdn outcome of the
// update endpoint can only be reached when the hostname reaches the handler
// without the authenticating hostname lookup in front of it.
func TestUpdateIPToRejectForeignHostnames(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "sub", Domain: "example.com", Ttl: 3600, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Expected no error on creating the test host but got %v", err)
	}

	resp := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(resp)
	c.Request = httptest.NewRequest(http.MethodGet, "/update?hostname=other.example.com&myip=1.2.3.4", nil)
	c.Request.RemoteAddr = "1.2.3.4:1234"
	c.Set("updateHost", host)

	h.UpdateIP(c)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("Expected UpdateIP with a foreign hostname to answer %d but got %d", http.StatusBadRequest, resp.Code)
	}
	if body := resp.Body.String(); body != "notfqdn\n" {
		t.Fatalf("Expected UpdateIP with a foreign hostname to answer notfqdn but got %s", body)
	}

	logs := new([]model.Log)
	if err := h.DB.Find(logs).Error; err != nil {
		t.Fatalf("Expected no error on fetching the log entries but got %v", err)
	}
	if len(*logs) != 1 {
		t.Fatalf("Expected one log entry but got %d", len(*logs))
	}
	if (*logs)[0].Message != "Hostname or combination of authenticated user and hostname is invalid" {
		t.Fatalf("Expected the log entry of the foreign hostname but got %s", (*logs)[0].Message)
	}
}

// The host is stored in the request context by the update authenticator,
// so a request without it is answered with the badauth outcome.
func TestUpdateIPToRejectRequestsWithoutHost(t *testing.T) {
	h := newTestHandler(t)

	resp := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(resp)
	c.Request = httptest.NewRequest(http.MethodGet, "/update?hostname=sub.example.com", nil)

	h.UpdateIP(c)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("Expected UpdateIP without a host to answer %d but got %d", http.StatusBadRequest, resp.Code)
	}
	if body := resp.Body.String(); body != "badauth\n" {
		t.Fatalf("Expected UpdateIP without a host to answer badauth but got %s", body)
	}
}

func TestRouterCreateHost(t *testing.T) {
	h := newTestHandler(t)
	router := setupRouter(h, false)

	form := url.Values{
		"hostname": {"sub"},
		"domain":   {"example.com"},
		"ttl":      {"3600"},
		"username": {"user"},
		"password": {"password"},
	}
	resp := postForm(t, router, "/admin/hosts/add", form)

	if resp.Code != http.StatusOK {
		t.Fatalf("Expected POST /admin/hosts/add to answer %d but got %d: %s", http.StatusOK, resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"Hostname":"sub"`) {
		t.Fatalf("Expected POST /admin/hosts/add to answer the stored host but got %s", resp.Body.String())
	}

	hosts := new([]model.Host)
	if err := h.DB.Find(hosts).Error; err != nil {
		t.Fatalf("Expected no error on fetching the hosts but got %v", err)
	}
	if len(*hosts) != 1 {
		t.Fatalf("Expected one stored host but got %d", len(*hosts))
	}

	resp = postForm(t, router, "/admin/hosts/add", form)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("Expected POST /admin/hosts/add with a duplicate to answer %d but got %d", http.StatusBadRequest, resp.Code)
	}
	if message := resp.Body.String(); message != `{"message":"hostname already exists"}` {
		t.Fatalf("Expected POST /admin/hosts/add with a duplicate to answer the duplicate message but got %s", message)
	}
}

func TestRouterRejectsInvalidHostForms(t *testing.T) {
	h := newTestHandler(t)
	router := setupRouter(h, false)

	invalid := []url.Values{
		{"domain": {"example.com"}, "ttl": {"3600"}, "username": {"user"}, "password": {"password"}},
		{"hostname": {"sub"}, "domain": {"example.com"}, "ttl": {"1"}, "username": {"user"}, "password": {"password"}},
		{"hostname": {"sub"}, "domain": {"example.com"}, "ttl": {"3600"}, "username": {"u"}, "password": {"password"}},
		{"hostname": {"sub"}, "domain": {"example.com"}, "ttl": {"3600"}, "username": {"user"}, "password": {"pass"}},
	}

	for _, form := range invalid {
		resp := postForm(t, router, "/admin/hosts/add", form)

		if resp.Code != http.StatusBadRequest {
			t.Fatalf("Expected POST /admin/hosts/add with an invalid form to answer %d but got %d", http.StatusBadRequest, resp.Code)
		}
		if !strings.HasPrefix(resp.Body.String(), `{"message":`) {
			t.Fatalf("Expected POST /admin/hosts/add with an invalid form to answer an error but got %s", resp.Body.String())
		}
	}
}

func TestRouterAnswersHostIdentifierErrors(t *testing.T) {
	router := setupRouter(newTestHandler(t), false)

	for _, target := range []string{"/admin/hosts/edit/abc", "/admin/hosts/delete/abc", "/admin/cnames/delete/abc", "/admin/logs/host/abc"} {
		resp := get(t, router, target)

		if resp.Code != http.StatusBadRequest {
			t.Fatalf("Expected GET %s with a non numeric id to answer %d but got %d", target, http.StatusBadRequest, resp.Code)
		}
		if message := resp.Body.String(); !strings.HasPrefix(message, `{"message":"strconv`) {
			t.Fatalf("Expected GET %s to answer the id error but got %s", target, message)
		}
	}

	resp := get(t, router, "/admin/hosts/edit/999")
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("Expected GET /admin/hosts/edit/999 to answer %d but got %d", http.StatusBadRequest, resp.Code)
	}
}

func TestRouterUpdateHostWithoutChanges(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "sub", Domain: "example.com", Ttl: 3600, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Expected no error on creating the test host but got %v", err)
	}
	router := setupRouter(h, false)

	form := url.Values{
		"hostname": {"sub"},
		"domain":   {"example.com"},
		"ttl":      {"3600"},
		"username": {"user"},
		"password": {"password"},
	}
	resp := postForm(t, router, "/admin/hosts/edit/"+strconv.FormatUint(uint64(host.ID), 10), form)

	if resp.Code != http.StatusOK {
		t.Fatalf("Expected POST /admin/hosts/edit/%d to answer %d but got %d: %s", host.ID, http.StatusOK, resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"Hostname":"sub"`) {
		t.Fatalf("Expected POST /admin/hosts/edit/%d to answer the stored host but got %s", host.ID, resp.Body.String())
	}

	updated := &model.Host{}
	if err := h.DB.First(updated, host.ID).Error; err != nil {
		t.Fatalf("Expected no error on fetching the host but got %v", err)
	}
	if updated.Ttl != 3600 || updated.UserName != "user" || updated.Password != "password" {
		t.Fatalf("Expected the host values to be stored but got %+v", updated)
	}
}

func TestRouterResolvesCNameTargetFromQuery(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "sub", Domain: "example.com", Ttl: 3600, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Expected no error on creating the test host but got %v", err)
	}
	router := setupRouter(h, false)

	form := url.Values{
		"hostname": {"cname"},
		"ttl":      {"3600"},
	}
	// The dns record cannot be pushed without a dns server, so the request is answered
	// with an error, but the resolved target has to be stored with the cname entry.
	resp := postForm(t, router, "/admin/cnames/add?target_id="+strconv.FormatUint(uint64(host.ID), 10), form)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("Expected POST /admin/cnames/add without a dns server to answer %d but got %d", http.StatusBadRequest, resp.Code)
	}

	cnames := new([]model.CName)
	if err := h.DB.Find(cnames).Error; err != nil {
		t.Fatalf("Expected no error on fetching the cnames but got %v", err)
	}
	if len(*cnames) != 1 {
		t.Fatalf("Expected one stored cname but got %d", len(*cnames))
	}
	if (*cnames)[0].TargetID != host.ID {
		t.Fatalf("Expected the cname to point at host %d but got %d", host.ID, (*cnames)[0].TargetID)
	}
	if (*cnames)[0].Hostname != "cname" {
		t.Fatalf("Expected the stored cname to be cname but got %s", (*cnames)[0].Hostname)
	}
}
