package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/benjaminbear/docker-ddns-server/dyndns/handler"
	"github.com/benjaminbear/docker-ddns-server/dyndns/model"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// The record updates and deletions push dns entries to a local bind instance
// with nsupdate, which is not part of the test environment. Therefore the
// outcomes that depend on a successful dns update (the "good" and "dnserr"
// answers and the 200 answers of the delete and cname routes) are not asserted
// here. Their database side effects are asserted instead, because they happen
// before the dns server is contacted.

// newTestDB opens a temporary database with all tables created.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	if err := db.AutoMigrate(&model.Host{}, &model.CName{}, &model.Log{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	return db
}

// parseTestEnvs parses the environment variables with the given admin login
// and returns if the admin routes have to be guarded.
func parseTestEnvs(t *testing.T, h *handler.Handler, adminLogin string) bool {
	t.Helper()

	t.Setenv("DDNS_ADMIN_LOGIN", adminLogin)
	t.Setenv("DDNS_DOMAINS", "example.com")
	t.Setenv("DDNS_TITLE", "Test Title")
	t.Setenv("DDNS_LOGOUT_URL", "")
	t.Setenv("DDNS_ALLOW_WILDCARD", "")
	t.Setenv("DDNS_CLEAR_LOG_INTERVAL", "")

	adminAuth, err := h.ParseEnvs()
	if err != nil {
		t.Fatalf("failed to parse environment variables: %v", err)
	}

	return adminAuth
}

// newTestHandler parses the environment variables of the auth disabled mode
// and returns a handler with a temporary database.
func newTestHandler(t *testing.T) *handler.Handler {
	t.Helper()

	h := &handler.Handler{DB: newTestDB(t)}
	if adminAuth := parseTestEnvs(t, h, ""); adminAuth {
		t.Fatal("Expected the admin auth to be disabled without DDNS_ADMIN_LOGIN")
	}
	if !h.DisableAdminAuth || !h.AuthAdmin {
		t.Fatal("Expected the admin routes to be unguarded without DDNS_ADMIN_LOGIN")
	}

	return h
}

// newTestRouter creates a router for a handler with a temporary database.
func newTestRouter(t *testing.T, h *handler.Handler, authAdmin bool) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	r := setupRouter(h, authAdmin)
	return r
}

// serveRequest performs a request against the router and returns the response.
func serveRequest(r *gin.Engine, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestRouteTable(t *testing.T) {
	r := newTestRouter(t, newTestHandler(t), false)

	got := make([]string, 0, len(r.Routes()))
	for _, route := range r.Routes() {
		got = append(got, route.Method+" "+route.Path)
	}
	sort.Strings(got)

	want := []string{
		"GET /",
		"GET /admin/",
		"GET /admin/cnames",
		"GET /admin/cnames/add",
		"GET /admin/cnames/delete/:id",
		"GET /admin/hosts",
		"GET /admin/hosts/add",
		"GET /admin/hosts/delete/:id",
		"GET /admin/hosts/edit/:id",
		"GET /admin/logs",
		"GET /admin/logs/host/:id",
		"GET /admin/logout",
		"GET /nic/update",
		"GET /ping",
		"GET /static/*filepath",
		"GET /update",
		"GET /v2/update",
		"GET /v3/update",
		"HEAD /static/*filepath",
		"POST /admin/cnames/add",
		"POST /admin/hosts/add",
		"POST /admin/hosts/edit/:id",
	}
	sort.Strings(want)

	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("Expected the routes\n%v\nbut got\n%v", strings.Join(want, "\n"), strings.Join(got, "\n"))
	}
}

func TestPingRoute(t *testing.T) {
	r := newTestRouter(t, newTestHandler(t), false)

	w := serveRequest(r, http.MethodGet, "/ping", "", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d but got %d", http.StatusOK, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Fatalf("Expected a json content type but got %q", contentType)
	}
	if w.Body.String() != "{\"message\":\"OK\"}" {
		t.Fatalf("Expected body %q but got %q", "{\"message\":\"OK\"}", w.Body.String())
	}
}

func TestRedirectsToAdmin(t *testing.T) {
	r := newTestRouter(t, newTestHandler(t), false)

	paths := []string{"/", "/unknown", "/unknown/", "/admin/hosts/delete/1/edit"}
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for _, path := range paths {
			w := serveRequest(r, method, path, "", nil)

			if w.Code != http.StatusMovedPermanently {
				t.Fatalf("Expected status %d for %s %s but got %d", http.StatusMovedPermanently, method, path, w.Code)
			}
			if location := w.Header().Get("Location"); location != "./admin/" {
				t.Fatalf("Expected location \"./admin/\" for %s %s but got %q", method, path, location)
			}
			if w.Body.Len() != 0 {
				t.Fatalf("Expected an empty body for %s %s but got %q", method, path, w.Body.String())
			}
		}
	}
}

func TestTrailingSlashRedirects(t *testing.T) {
	r := newTestRouter(t, newTestHandler(t), false)

	tests := map[string]string{
		"/admin":        "/admin/",
		"/admin/hosts/": "/admin/hosts",
		"/update/":      "/update",
		"/ping/":        "/ping",
	}
	for path, want := range tests {
		w := serveRequest(r, http.MethodGet, path, "", nil)

		if w.Code != http.StatusMovedPermanently {
			t.Fatalf("Expected status %d for %s but got %d", http.StatusMovedPermanently, path, w.Code)
		}
		if location := w.Header().Get("Location"); location != want {
			t.Fatalf("Expected location %q for %s but got %q", want, path, location)
		}
		if !strings.Contains(w.Body.String(), "Moved Permanently") {
			t.Fatalf("Expected the redirect body of net/http for %s but got %q", path, w.Body.String())
		}
	}
}

func TestStaticFiles(t *testing.T) {
	r := newTestRouter(t, newTestHandler(t), false)

	w := serveRequest(r, http.MethodGet, "/static/css/bootstrap.min.css", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d for the css file but got %d", http.StatusOK, w.Code)
	}
	if !strings.Contains(w.Body.String(), "Bootstrap") {
		t.Fatalf("Expected the css file to be served but got %q", w.Body.String())
	}

	// directory requests are not listed
	for _, path := range []string{"/static/", "/static/css/"} {
		w = serveRequest(r, http.MethodGet, path, "", nil)
		if w.Code != http.StatusNotFound {
			t.Fatalf("Expected status %d for %s but got %d", http.StatusNotFound, path, w.Code)
		}
		if strings.Contains(w.Body.String(), "bootstrap") {
			t.Fatalf("Expected no directory listing for %s but got %q", path, w.Body.String())
		}
	}

	// a directory path without its trailing slash is redirected to it
	w = serveRequest(r, http.MethodGet, "/static/css", "", nil)
	if w.Code != http.StatusMovedPermanently {
		t.Fatalf("Expected status %d for /static/css but got %d", http.StatusMovedPermanently, w.Code)
	}
	if location := w.Header().Get("Location"); location != "css/" {
		t.Fatalf("Expected location \"css/\" for /static/css but got %q", location)
	}

	// files that do not exist are answered by the no route handler
	w = serveRequest(r, http.MethodGet, "/static/css/nope.css", "", nil)
	if w.Code != http.StatusMovedPermanently {
		t.Fatalf("Expected status %d for a missing file but got %d", http.StatusMovedPermanently, w.Code)
	}
	if location := w.Header().Get("Location"); location != "./admin/" {
		t.Fatalf("Expected location \"./admin/\" for a missing file but got %q", location)
	}
}

func TestAdminPagesRender(t *testing.T) {
	h := newTestHandler(t)
	r := newTestRouter(t, h, false)

	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	paths := []string{
		"/admin/",
		"/admin/hosts",
		"/admin/hosts/add",
		"/admin/hosts/edit/1",
		"/admin/cnames",
		"/admin/cnames/add",
		"/admin/logs",
		"/admin/logs/host/1",
	}
	for _, path := range paths {
		w := serveRequest(r, http.MethodGet, path, "", nil)

		if w.Code != http.StatusOK {
			t.Fatalf("Expected status %d for %s but got %d: %s", http.StatusOK, path, w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "<!DOCTYPE html>") {
			t.Fatalf("Expected a html document for %s but got %q", path, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "<title>Test Title</title>") {
			t.Fatalf("Expected the title in the html document for %s", path)
		}
		if !strings.HasSuffix(strings.TrimSpace(w.Body.String()), "</html>") {
			t.Fatalf("Expected the master layout to be rendered for %s", path)
		}
	}
}

func TestLogoutRedirects(t *testing.T) {
	h := newTestHandler(t)
	r := newTestRouter(t, h, false)

	w := serveRequest(r, http.MethodGet, "/admin/logout", "", nil)
	if w.Code != http.StatusFound {
		t.Fatalf("Expected status %d but got %d", http.StatusFound, w.Code)
	}
	if location := w.Header().Get("Location"); location != "../" {
		t.Fatalf("Expected location \"../\" but got %q", location)
	}
	if w.Body.Len() != 0 {
		t.Fatalf("Expected an empty body but got %q", w.Body.String())
	}

	t.Setenv("DDNS_LOGOUT_URL", "https://logout.example.com/?next=admin")
	logoutUrl, err := h.ParseEnvs()
	if err != nil {
		t.Fatalf("Failed to parse the environment variables: %v", err)
	}
	if logoutUrl {
		t.Fatal("Expected the admin auth to stay disabled")
	}

	w = serveRequest(r, http.MethodGet, "/admin/logout", "", nil)
	if w.Code != http.StatusFound {
		t.Fatalf("Expected status %d but got %d", http.StatusFound, w.Code)
	}
	if location := w.Header().Get("Location"); location != "https://logout.example.com/?next=admin" {
		t.Fatalf("Expected the logout url verbatim but got %q", location)
	}
}

func TestAdminRouteChallengesWithoutCredentials(t *testing.T) {
	h := &handler.Handler{DB: newTestDB(t)}
	adminAuth := parseTestEnvs(t, h, "admin:admin-test-password")
	if !adminAuth {
		t.Fatal("Expected the admin auth to be enabled with DDNS_ADMIN_LOGIN")
	}

	r := newTestRouter(t, h, adminAuth)

	w := serveRequest(r, http.MethodGet, "/admin/hosts", "", nil)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("Expected status %d but got %d", http.StatusUnauthorized, w.Code)
	}
	if challenge := w.Header().Get("WWW-Authenticate"); challenge != `Basic realm="Restricted"` {
		t.Fatalf("Expected the basic auth challenge but got %q", challenge)
	}
	if w.Body.Len() != 0 {
		t.Fatalf("Expected an empty body but got %q", w.Body.String())
	}

	// a wrong scheme, undecodable credentials and wrong passwords are challenged too
	headers := []map[string]string{
		{"Authorization": "Bearer abc"},
		{"Authorization": "Basic not-base64"},
		{"Authorization": "Basic YWRtaW4="}, // "admin" without colon
		{"Authorization": "Basic " + basicAuth("admin", "wrong")},
	}
	for _, header := range headers {
		w = serveRequest(r, http.MethodGet, "/admin/hosts", "", header)

		if w.Code != http.StatusUnauthorized {
			t.Fatalf("Expected status %d with %v but got %d", http.StatusUnauthorized, header, w.Code)
		}
		if challenge := w.Header().Get("WWW-Authenticate"); challenge != `Basic realm="Restricted"` {
			t.Fatalf("Expected the basic auth challenge with %v but got %q", header, challenge)
		}
	}

	// the scheme token is compared case insensitively
	w = serveRequest(r, http.MethodGet, "/admin/hosts", "", map[string]string{"Authorization": "basic " + basicAuth("admin", "admin-test-password")})
	if w.Code == http.StatusUnauthorized {
		t.Fatalf("Expected the lowercase basic scheme to be accepted but got status %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "<!DOCTYPE html>") {
		t.Fatalf("Expected the admin site with valid credentials but got %q", w.Body.String())
	}
}

func TestCreateHost(t *testing.T) {
	h := newTestHandler(t)
	r := newTestRouter(t, h, false)

	form := "hostname=myhost&domain=example.com&ttl=60&username=user&password=password"
	w := serveRequest(r, http.MethodPost, "/admin/hosts/add", form, formHeader())

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d but got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}
	host := &model.Host{}
	if err := json.Unmarshal(w.Body.Bytes(), host); err != nil {
		t.Fatalf("Expected the created host as json but got %q: %v", w.Body.String(), err)
	}
	if host.Hostname != "myhost" || host.Domain != "example.com" || host.Ttl != 60 {
		t.Fatalf("Expected the created host to be stored but got %v", host)
	}

	// a duplicated hostname is rejected
	w = serveRequest(r, http.MethodPost, "/admin/hosts/add", "hostname=myhost&domain=example.com&ttl=60&username=other&password=password", formHeader())
	if w.Code != http.StatusBadRequest || w.Body.String() != "{\"message\":\"hostname already exists\"}" {
		t.Fatalf("Expected the duplicate hostname error but got status %d: %s", w.Code, w.Body.String())
	}

	// invalid form data is rejected
	invalidForms := map[string]string{
		"missing hostname": "domain=example.com&ttl=60&username=user&password=password",
		"invalid hostname": "hostname=not_a_valid_host!&domain=example.com&ttl=60&username=user&password=password",
		"invalid domain":   "hostname=myhost2&domain=example&ttl=60&username=user&password=password",
		"invalid ttl":      "hostname=myhost2&domain=example.com&ttl=abc&username=user&password=password",
		"too small ttl":    "hostname=myhost2&domain=example.com&ttl=10&username=user&password=password",
		"short password":   "hostname=myhost2&domain=example.com&ttl=60&username=user&password=pw",
	}
	for name, form := range invalidForms {
		w = serveRequest(r, http.MethodPost, "/admin/hosts/add", form, formHeader())

		if w.Code != http.StatusBadRequest {
			t.Fatalf("Expected status %d for the %s but got %d", http.StatusBadRequest, name, w.Code)
		}
		if !strings.HasPrefix(w.Body.String(), "{\"message\":") {
			t.Fatalf("Expected a json error message for the %s but got %q", name, w.Body.String())
		}
	}

	// the host entry is persisted
	hosts := new([]model.Host)
	if err := h.DB.Find(hosts).Error; err != nil {
		t.Fatalf("Failed to fetch the hosts: %v", err)
	}
	if len(*hosts) != 1 || (*hosts)[0].Hostname != "myhost" {
		t.Fatalf("Expected only the valid host to be stored but got: %v", *hosts)
	}
}

func TestUpdateHost(t *testing.T) {
	h := newTestHandler(t)
	r := newTestRouter(t, h, false)

	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	// the same values do not force a dns record update
	form := "hostname=myhost&domain=example.com&ttl=60&username=user&password=password"
	w := serveRequest(r, http.MethodPost, "/admin/hosts/edit/1", form, formHeader())
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d but got %d: %s", http.StatusOK, w.Code, w.Body.String())
	}

	// a new ttl and username are stored, the empty ip prevents the dns update
	form = "hostname=myhost&domain=example.com&ttl=120&username=otheruser&password=password"
	w = serveRequest(r, http.MethodPost, "/admin/hosts/edit/1", form, formHeader())
	if w.Code != http.StatusBadRequest || w.Body.String() != "{\"message\":\"ip  is not a valid ip\"}" {
		t.Fatalf("Expected the record update error for the changed ttl but got status %d: %s", w.Code, w.Body.String())
	}
	if err := h.DB.First(host, 1).Error; err != nil {
		t.Fatalf("Failed to fetch the host: %v", err)
	}
	if host.Ttl != 120 || host.UserName != "otheruser" {
		t.Fatalf("Expected the updated host to be stored but got: %v", host)
	}

	// invalid form data is rejected
	w = serveRequest(r, http.MethodPost, "/admin/hosts/edit/1", "hostname=myhost&domain=example.com&ttl=10&username=user&password=password", formHeader())
	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d but got %d", http.StatusBadRequest, w.Code)
	}

	// unknown or invalid ids are rejected
	for _, id := range []string{"abc", "999"} {
		w = serveRequest(r, http.MethodPost, "/admin/hosts/edit/"+id, form, formHeader())
		if w.Code != http.StatusBadRequest {
			t.Fatalf("Expected status %d for the id %s but got %d", http.StatusBadRequest, id, w.Code)
		}
		if !strings.HasPrefix(w.Body.String(), "{\"message\":") {
			t.Fatalf("Expected a json error message for the id %s but got %q", id, w.Body.String())
		}
	}
}

func TestDeleteHostRemovesEntries(t *testing.T) {
	h := newTestHandler(t)
	r := newTestRouter(t, h, false)

	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}
	cname := &model.CName{Hostname: "alias", TargetID: host.ID, Target: *host, Ttl: 60}
	if err := h.DB.Create(cname).Error; err != nil {
		t.Fatalf("Failed to create the cname: %v", err)
	}
	if err := h.CreateLogEntry(&model.Log{HostID: host.ID, Status: true}); err != nil {
		t.Fatalf("Failed to create the log entry: %v", err)
	}

	w := serveRequest(r, http.MethodGet, "/admin/hosts/delete/1", "", nil)

	// the host, its log entries and the cnames pointing at it are deleted,
	// the status code is not asserted because deleting the dns record depends
	// on the dns server of the deployment
	if err := h.DB.First(host, 1).Error; err == nil {
		t.Fatal("Expected the host to be deleted")
	}
	cnames := new([]model.CName)
	if err := h.DB.Find(cnames).Error; err != nil {
		t.Fatalf("Failed to fetch the cnames: %v", err)
	}
	if len(*cnames) != 0 {
		t.Fatalf("Expected the cnames of the host to be deleted but got: %v", *cnames)
	}
	logs := new([]model.Log)
	if err := h.DB.Find(logs).Error; err != nil {
		t.Fatalf("Failed to fetch the logs: %v", err)
	}
	if len(*logs) != 0 {
		t.Fatalf("Expected the log entries of the host to be deleted but got: %v", *logs)
	}

	// unknown or invalid ids are rejected
	for _, id := range []string{"abc", "999"} {
		w = serveRequest(r, http.MethodGet, "/admin/hosts/delete/"+id, "", nil)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("Expected status %d for the id %s but got %d", http.StatusBadRequest, id, w.Code)
		}
		if !strings.HasPrefix(w.Body.String(), "{\"message\":") {
			t.Fatalf("Expected a json error message for the id %s but got %q", id, w.Body.String())
		}
	}
}

func TestCreateCNameResolvesTarget(t *testing.T) {
	h := newTestHandler(t)
	r := newTestRouter(t, h, false)

	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	// the posted form is read first
	w := serveRequest(r, http.MethodPost, "/admin/cnames/add", "hostname=alias&ttl=60&target_id=1", formHeader())
	if w.Code != http.StatusOK && w.Code != http.StatusBadRequest {
		t.Fatalf("Expected the cname to be created but got status %d: %s", w.Code, w.Body.String())
	}

	cname := &model.CName{}
	if err := h.DB.Preload("Target").First(cname).Error; err != nil {
		t.Fatalf("Expected the cname to be stored but got: %v", err)
	}
	if cname.Hostname != "alias" || cname.TargetID != host.ID || cname.Target.Hostname != "myhost" {
		t.Fatalf("Expected the cname with the resolved target but got: %v", cname)
	}

	// the query string is used as fallback
	w = serveRequest(r, http.MethodPost, "/admin/cnames/add?target_id=1", "hostname=alias2&ttl=60", formHeader())
	if w.Code != http.StatusOK && w.Code != http.StatusBadRequest {
		t.Fatalf("Expected the cname to be created but got status %d: %s", w.Code, w.Body.String())
	}
	cname = &model.CName{}
	if err := h.DB.Preload("Target").Where(&model.CName{Hostname: "alias2"}).First(cname).Error; err != nil {
		t.Fatalf("Expected the cname of the query target to be stored but got: %v", err)
	}
	if cname.TargetID != host.ID {
		t.Fatalf("Expected the query target to be resolved but got: %v", cname.Target)
	}

	// an unknown target is rejected
	w = serveRequest(r, http.MethodPost, "/admin/cnames/add", "hostname=alias3&ttl=60&target_id=999", formHeader())
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "record not found") {
		t.Fatalf("Expected the unknown target error but got status %d: %s", w.Code, w.Body.String())
	}

	// a hostname that already exists as host is rejected
	w = serveRequest(r, http.MethodPost, "/admin/cnames/add", "hostname=myhost&ttl=60&target_id=1", formHeader())
	if w.Code != http.StatusBadRequest || w.Body.String() != "{\"message\":\"hostname already exists\"}" {
		t.Fatalf("Expected the duplicate hostname error but got status %d: %s", w.Code, w.Body.String())
	}

	// invalid form data is rejected
	w = serveRequest(r, http.MethodPost, "/admin/cnames/add", "hostname=alias4&ttl=5&target_id=1", formHeader())
	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d but got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUpdateEndpointsAnswerDyndnsProtocol(t *testing.T) {
	h := newTestHandler(t)
	r := newTestRouter(t, h, false)

	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	paths := []string{"/update", "/nic/update", "/v2/update", "/v3/update"}
	for _, path := range paths {
		// without credentials the update routes challenge the caller
		w := serveRequest(r, http.MethodGet, path+"?hostname=myhost.example.com&myip=1.2.3.4", "", nil)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("Expected status %d for %s but got %d", http.StatusUnauthorized, path, w.Code)
		}
		if challenge := w.Header().Get("WWW-Authenticate"); challenge != `Basic realm="Restricted"` {
			t.Fatalf("Expected the basic auth challenge for %s but got %q", path, challenge)
		}

		// wrong credentials are challenged
		w = serveRequest(r, http.MethodGet, path+"?hostname=myhost.example.com&myip=1.2.3.4", "", basicAuthHeader("user", "wrong"))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("Expected status %d for %s with wrong credentials but got %d", http.StatusUnauthorized, path, w.Code)
		}

		// a hostname that does not match the credentials is challenged
		w = serveRequest(r, http.MethodGet, path+"?hostname=myhost&myip=1.2.3.4", "", basicAuthHeader("user", "password"))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("Expected status %d for %s with an invalid hostname but got %d", http.StatusUnauthorized, path, w.Code)
		}

		// the caller ip cannot be resolved, so the request is a bad request
		req := httptest.NewRequest(http.MethodGet, path+"?hostname=myhost.example.com&myip=1.2.3.4", nil)
		req.RemoteAddr = "no-port-in-address"
		req.SetBasicAuth("user", "password")
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("Expected status %d for %s with valid credentials but got %d", http.StatusBadRequest, path, w.Code)
		}
		if w.Body.String() != "badrequest\n" {
			t.Fatalf("Expected body \"badrequest\\n\" for %s but got %q", path, w.Body.String())
		}

		// the request is logged
		logs := new([]model.Log)
		if err := h.DB.Where(&model.Log{HostID: host.ID}).Find(logs).Error; err != nil {
			t.Fatalf("Failed to fetch the logs for %s: %v", path, err)
		}
		if len(*logs) == 0 {
			t.Fatalf("Expected a log entry for %s", path)
		}
	}
}

func TestHostAndLogRoutesAnswerIdErrors(t *testing.T) {
	h := newTestHandler(t)
	r := newTestRouter(t, h, false)

	tests := map[string]string{
		"/admin/hosts/edit/abc":    "strconv.Atoi: parsing \"abc\": invalid syntax",
		"/admin/hosts/edit/999":    "record not found",
		"/admin/hosts/delete/abc":  "strconv.Atoi: parsing \"abc\": invalid syntax",
		"/admin/hosts/delete/999":  "record not found",
		"/admin/cnames/delete/abc": "strconv.Atoi: parsing \"abc\": invalid syntax",
		"/admin/cnames/delete/999": "record not found",
		"/admin/logs/host/abc":     "strconv.Atoi: parsing \"abc\": invalid syntax",
	}
	for path, message := range tests {
		w := serveRequest(r, http.MethodGet, path, "", nil)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("Expected status %d for %s but got %d", http.StatusBadRequest, path, w.Code)
		}
		if want := fmt.Sprintf("{\"message\":%q}", message); w.Body.String() != want {
			t.Fatalf("Expected the error %q for %s but got %q", want, path, w.Body.String())
		}
	}
}

// formHeader returns the header of a posted url encoded form.
func formHeader() map[string]string {
	return map[string]string{"Content-Type": "application/x-www-form-urlencoded"}
}

// basicAuthHeader returns the header of basic auth credentials.
func basicAuthHeader(username, password string) map[string]string {
	return map[string]string{"Authorization": "Basic " + basicAuth(username, password)}
}

// basicAuth encodes credentials the way the Authorization header expects them.
func basicAuth(username, password string) string {
	return base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
}
