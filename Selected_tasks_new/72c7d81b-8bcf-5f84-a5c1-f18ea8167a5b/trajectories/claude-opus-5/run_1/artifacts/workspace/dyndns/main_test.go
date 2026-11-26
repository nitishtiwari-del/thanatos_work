package main

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/benjaminbear/docker-ddns-server/dyndns/handler"
	"github.com/benjaminbear/docker-ddns-server/dyndns/model"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
	migrationAdminUser     = "admin"
	migrationAdminPassword = "adminpw"
	migrationHostUser      = "testhostuser"
	migrationHostPassword  = "testhostpw"
)

// migrationHandler builds a handler on an own in memory database.
func migrationHandler(t *testing.T) *handler.Handler {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("could not open database: %v", err)
	}

	if err = db.AutoMigrate(&model.Host{}, &model.CName{}, &model.Log{}); err != nil {
		t.Fatalf("could not migrate database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("could not get database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Logf("could not close database: %v", err)
		}
	})

	return &handler.Handler{
		DB:     db,
		Title:  "Test DynDNS",
		Config: handler.Envs{AdminLogin: migrationAdminUser + ":" + migrationAdminPassword, Domains: []string{"example.com"}},
	}
}

// migrationRouter builds a router with admin authentication enabled.
func migrationRouter(t *testing.T) (*gin.Engine, *handler.Handler) {
	t.Helper()

	h := migrationHandler(t)

	return setupRouter(h, true), h
}

func migrationBasicAuth(username, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))
}

func migrationRequest(t *testing.T, e *gin.Engine, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	return rec
}

func migrationAdminRequest(t *testing.T, e *gin.Engine, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, target, nil)
	req.Header.Set("Authorization", migrationBasicAuth(migrationAdminUser, migrationAdminPassword))

	return migrationRequest(t, e, req)
}

// migrationCreateHost stores a host that the update endpoints can authenticate against.
func migrationCreateHost(t *testing.T, h *handler.Handler) *model.Host {
	t.Helper()

	host := &model.Host{
		Hostname:   "testhost",
		Domain:     "example.com",
		Ttl:        3600,
		UserName:   migrationHostUser,
		Password:   migrationHostPassword,
		LastUpdate: time.Now(),
	}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("could not create host: %v", err)
	}

	return host
}

func TestMigratedPing(t *testing.T) {
	e, _ := migrationRouter(t)

	rec := migrationRequest(t, e, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if body := rec.Body.String(); body != `{"message":"OK"}` {
		t.Errorf("unexpected body %q", body)
	}

	if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/json") {
		t.Errorf("unexpected content type %q", contentType)
	}
}

func TestMigratedRedirectToAdmin(t *testing.T) {
	e, _ := migrationRouter(t)

	for _, target := range []string{"/", "/unknown", "/admin/hosts/"} {
		rec := migrationRequest(t, e, httptest.NewRequest(http.MethodGet, target, nil))
		if rec.Code != http.StatusMovedPermanently {
			t.Errorf("%s: expected status %d, got %d", target, http.StatusMovedPermanently, rec.Code)
		}

		if location := rec.Header().Get("Location"); location != "./admin/" {
			t.Errorf("%s: unexpected location %q", target, location)
		}

		if body := rec.Body.String(); body != "" {
			t.Errorf("%s: expected empty body, got %q", target, body)
		}
	}
}

func TestMigratedLogoutRedirect(t *testing.T) {
	e, h := migrationRouter(t)

	rec := migrationAdminRequest(t, e, http.MethodGet, "/admin/logout")
	if rec.Code != http.StatusFound {
		t.Fatalf("expected status %d, got %d", http.StatusFound, rec.Code)
	}

	if location := rec.Header().Get("Location"); location != "../" {
		t.Errorf("unexpected location %q", location)
	}

	h.LogoutUrl = "https://sso.example.com/logout"
	rec = migrationAdminRequest(t, e, http.MethodGet, "/admin/logout")
	if location := rec.Header().Get("Location"); location != h.LogoutUrl {
		t.Errorf("unexpected location %q", location)
	}
}

func TestMigratedAdminAuthChallenge(t *testing.T) {
	e, _ := migrationRouter(t)

	tests := map[string]string{
		"no credentials":      "",
		"no basic scheme":     "Bearer sometoken",
		"invalid base64":      "Basic notbase64!",
		"no separator":        "Basic " + base64.StdEncoding.EncodeToString([]byte("adminadminpw")),
		"invalid credentials": migrationBasicAuth(migrationAdminUser, "wrongpw"),
	}

	for name, authorization := range tests {
		req := httptest.NewRequest(http.MethodGet, "/admin/hosts", nil)
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}

		rec := migrationRequest(t, e, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: expected status %d, got %d", name, http.StatusUnauthorized, rec.Code)
		}

		if challenge := rec.Header().Get("WWW-Authenticate"); challenge != `Basic realm="Restricted"` {
			t.Errorf("%s: unexpected challenge %q", name, challenge)
		}

		if body := rec.Body.String(); body != "" {
			t.Errorf("%s: expected empty body, got %q", name, body)
		}
	}
}

func TestMigratedAdminPagesRender(t *testing.T) {
	e, h := migrationRouter(t)
	host := migrationCreateHost(t, h)

	targets := []string{
		"/admin/",
		"/admin/hosts",
		"/admin/hosts/add",
		fmt.Sprintf("/admin/hosts/edit/%d", host.ID),
		"/admin/cnames",
		"/admin/cnames/add",
		"/admin/logs",
		fmt.Sprintf("/admin/logs/host/%d", host.ID),
	}

	for _, target := range targets {
		rec := migrationAdminRequest(t, e, http.MethodGet, target)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: expected status %d, got %d (%s)", target, http.StatusOK, rec.Code, rec.Body.String())
			continue
		}

		if body := rec.Body.String(); !strings.Contains(body, "<html") || !strings.Contains(body, h.Title) {
			t.Errorf("%s: unexpected body %q", target, body)
		}
	}
}

func TestMigratedAdminAuthDisabled(t *testing.T) {
	h := migrationHandler(t)
	h.Config.AdminLogin = ""
	h.AuthAdmin = true
	h.DisableAdminAuth = true
	e := setupRouter(h, false)

	rec := migrationRequest(t, e, httptest.NewRequest(http.MethodGet, "/admin/hosts", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestMigratedUnauthorizedHandler(t *testing.T) {
	h := migrationHandler(t)
	e := setupRouter(h, false)

	rec := migrationRequest(t, e, httptest.NewRequest(http.MethodGet, "/admin/hosts", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if body := rec.Body.String(); body != `{"message":"`+handler.UNAUTHORIZED+`"}` {
		t.Errorf("unexpected body %q", body)
	}
}

func TestMigratedStaticFiles(t *testing.T) {
	e, _ := migrationRouter(t)

	rec := migrationRequest(t, e, httptest.NewRequest(http.MethodGet, "/static/css/narrow-jumbotron.css", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if rec.Body.Len() == 0 {
		t.Error("expected static file content")
	}
}

func TestMigratedCreateHost(t *testing.T) {
	e, h := migrationRouter(t)

	form := url.Values{}
	form.Set("hostname", "newhost")
	form.Set("domain", "example.com")
	form.Set("ttl", "3600")
	form.Set("username", "newhostuser")
	form.Set("password", "newhostpw")

	req := httptest.NewRequest(http.MethodPost, "/admin/hosts/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", migrationBasicAuth(migrationAdminUser, migrationAdminPassword))

	rec := migrationRequest(t, e, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d (%s)", http.StatusOK, rec.Code, rec.Body.String())
	}

	host := &model.Host{}
	if err := h.DB.Where(&model.Host{Hostname: "newhost"}).First(host).Error; err != nil {
		t.Fatalf("host was not stored: %v", err)
	}

	if host.Domain != "example.com" || host.Ttl != 3600 || host.UserName != "newhostuser" {
		t.Errorf("unexpected stored host %+v", host)
	}

	if host.LastUpdate.IsZero() {
		t.Error("expected last update to be set")
	}

	// a second host with the same hostname and domain is rejected
	req = httptest.NewRequest(http.MethodPost, "/admin/hosts/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", migrationBasicAuth(migrationAdminUser, migrationAdminPassword))

	rec = migrationRequest(t, e, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if body := rec.Body.String(); body != `{"message":"hostname already exists"}` {
		t.Errorf("unexpected body %q", body)
	}
}

func TestMigratedCreateHostValidation(t *testing.T) {
	e, _ := migrationRouter(t)

	form := url.Values{}
	form.Set("hostname", "invalidhost")
	form.Set("domain", "example.com")
	form.Set("ttl", "10")
	form.Set("username", "invalidhostuser")
	form.Set("password", "short")

	req := httptest.NewRequest(http.MethodPost, "/admin/hosts/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", migrationBasicAuth(migrationAdminUser, migrationAdminPassword))

	rec := migrationRequest(t, e, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if body := rec.Body.String(); !strings.Contains(body, "Ttl") || !strings.Contains(body, "Password") {
		t.Errorf("unexpected body %q", body)
	}
}

func TestMigratedUpdateHostIdentifier(t *testing.T) {
	e, _ := migrationRouter(t)

	for _, target := range []string{"/admin/hosts/edit/notanumber", "/admin/hosts/delete/9999", "/admin/logs/host/notanumber"} {
		rec := migrationAdminRequest(t, e, http.MethodGet, target)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: expected status %d, got %d", target, http.StatusBadRequest, rec.Code)
		}

		if !strings.HasPrefix(rec.Body.String(), `{"message":"`) {
			t.Errorf("%s: unexpected body %q", target, rec.Body.String())
		}
	}
}

func TestMigratedUpdateIPAuthentication(t *testing.T) {
	e, h := migrationRouter(t)
	host := migrationCreateHost(t, h)

	for _, path := range []string{"/update", "/nic/update", "/v2/update", "/v3/update"} {
		// unknown credentials are challenged
		req := httptest.NewRequest(http.MethodGet, path+"?hostname=testhost.example.com", nil)
		req.Header.Set("Authorization", migrationBasicAuth(migrationHostUser, "wrongpw"))

		rec := migrationRequest(t, e, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: expected status %d, got %d", path, http.StatusUnauthorized, rec.Code)
		}

		if challenge := rec.Header().Get("WWW-Authenticate"); challenge != `Basic realm="Restricted"` {
			t.Errorf("%s: unexpected challenge %q", path, challenge)
		}

		// a hostname of another host is not a fully qualified domain name of the authenticated host
		req = httptest.NewRequest(http.MethodGet, path+"?hostname=otherhost.example.com", nil)
		req.Header.Set("Authorization", migrationBasicAuth(migrationHostUser, migrationHostPassword))

		rec = migrationRequest(t, e, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: expected status %d, got %d", path, http.StatusUnauthorized, rec.Code)
		}
	}

	if host.ID == 0 {
		t.Fatal("expected host to be stored")
	}
}

func TestMigratedCreateCNameTarget(t *testing.T) {
	tests := []struct {
		name  string
		form  url.Values
		query string
	}{
		{
			name: "target id is posted",
			form: url.Values{"hostname": {"postedcname"}, "ttl": {"3600"}, "target_id": {"1"}},
		},
		{
			name:  "target id is sent as query parameter",
			form:  url.Values{"hostname": {"querycname"}, "ttl": {"3600"}},
			query: "?target_id=1",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e, h := migrationRouter(t)
			host := migrationCreateHost(t, h)

			req := httptest.NewRequest(http.MethodPost, "/admin/cnames/add"+test.query, strings.NewReader(test.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Authorization", migrationBasicAuth(migrationAdminUser, migrationAdminPassword))

			// the dns server is not reachable in a unit test, so only the
			// stored cname is of interest here
			migrationRequest(t, e, req)

			cname := &model.CName{}
			if err := h.DB.Where(&model.CName{Hostname: test.form.Get("hostname")}).First(cname).Error; err != nil {
				t.Fatalf("cname was not stored: %v", err)
			}

			if cname.TargetID != host.ID {
				t.Errorf("unexpected target id %d", cname.TargetID)
			}

			if cname.Ttl != 3600 {
				t.Errorf("unexpected ttl %d", cname.Ttl)
			}
		})
	}
}

// migrationUpdateRequest builds an authenticated dyndns update request.
func migrationUpdateRequest(t *testing.T, query string) *http.Request {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/update?"+query, nil)
	req.Header.Set("Authorization", migrationBasicAuth(migrationHostUser, migrationHostPassword))

	return req
}

// migrationSingleLog returns the only log entry that is expected to exist.
func migrationSingleLog(t *testing.T, h *handler.Handler) *model.Log {
	t.Helper()

	logs := new([]model.Log)
	if err := h.DB.Find(logs).Error; err != nil {
		t.Fatalf("could not read logs: %v", err)
	}

	if len(*logs) != 1 {
		t.Fatalf("expected one log entry, got %d", len(*logs))
	}

	return &(*logs)[0]
}

func TestMigratedUpdateIPBadAuth(t *testing.T) {
	h := migrationHandler(t)

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/update?hostname=testhost.example.com", nil)

	// without an authenticated host in the request context there is nothing to update
	h.UpdateIP(c)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if body := rec.Body.String(); body != "badauth\n" {
		t.Errorf("unexpected body %q", body)
	}
}

func TestMigratedUpdateIPWithoutCallerIP(t *testing.T) {
	e, h := migrationRouter(t)
	migrationCreateHost(t, h)

	req := migrationUpdateRequest(t, "hostname=testhost.example.com")
	req.RemoteAddr = "nohostport"

	rec := migrationRequest(t, e, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if body := rec.Body.String(); body != "badrequest\n" {
		t.Errorf("unexpected body %q", body)
	}

	if contentType := rec.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/plain") {
		t.Errorf("unexpected content type %q", contentType)
	}

	if message := migrationSingleLog(t, h).Message; message != "Bad Request: Unable to get caller IP" {
		t.Errorf("unexpected log message %q", message)
	}
}

func TestMigratedUpdateIPNotFqdn(t *testing.T) {
	e, h := migrationRouter(t)
	migrationCreateHost(t, h)

	// the host is authenticated by its credentials, but the requested
	// hostname is not the fqdn of that host
	req := migrationUpdateRequest(t, "hostname=testhost.")
	req.RemoteAddr = "203.0.113.5:4711"

	rec := migrationRequest(t, e, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d (%s)", http.StatusBadRequest, rec.Code, rec.Body.String())
	}

	if body := rec.Body.String(); body != "notfqdn\n" {
		t.Errorf("unexpected body %q", body)
	}

	if message := migrationSingleLog(t, h).Message; message != "Hostname or combination of authenticated user and hostname is invalid" {
		t.Errorf("unexpected log message %q", message)
	}
}

func TestMigratedUpdateIPInvalidIP(t *testing.T) {
	e, h := migrationRouter(t)
	migrationCreateHost(t, h)

	// neither the sent ip nor the caller ip is a valid ip address
	req := migrationUpdateRequest(t, "hostname=testhost.example.com&myip=notanip")
	req.RemoteAddr = "noip:4711"

	rec := migrationRequest(t, e, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if body := rec.Body.String(); body != "badrequest\n" {
		t.Errorf("unexpected body %q", body)
	}

	if message := migrationSingleLog(t, h).Message; message != "Bad Request: Sent IP is invalid" {
		t.Errorf("unexpected log message %q", message)
	}
}

func TestMigratedUpdateIPCallerIP(t *testing.T) {
	tests := []struct {
		name     string
		realIP   string
		callerIP string
	}{
		{name: "public forwarded address is used", realIP: "203.0.113.1", callerIP: "203.0.113.1"},
		{name: "private forwarded address is ignored", realIP: "192.168.1.5", callerIP: "198.51.100.7"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e, h := migrationRouter(t)
			migrationCreateHost(t, h)

			req := migrationUpdateRequest(t, "hostname=testhost.&myip=notanip")
			req.Header.Set("X-Real-Ip", test.realIP)
			req.RemoteAddr = "198.51.100.7:4711"

			// an invalid hostname stops the request before the dns server is called
			if rec := migrationRequest(t, e, req); rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
			}

			if callerIP := migrationSingleLog(t, h).CallerIP; callerIP != test.callerIP {
				t.Errorf("unexpected caller ip %q", callerIP)
			}
		})
	}
}

func TestMigratedRegisteredRoutes(t *testing.T) {
	e, _ := migrationRouter(t)

	expected := map[string]bool{
		"GET /ping":                    false,
		"GET /":                        false,
		"GET /static/*filepath":        false,
		"GET /admin/":                  false,
		"GET /admin/hosts":             false,
		"GET /admin/hosts/add":         false,
		"GET /admin/hosts/edit/:id":    false,
		"GET /admin/hosts/delete/:id":  false,
		"GET /admin/cnames":            false,
		"GET /admin/cnames/add":        false,
		"GET /admin/cnames/delete/:id": false,
		"GET /admin/logs":              false,
		"GET /admin/logs/host/:id":     false,
		"GET /admin/logout":            false,
		"POST /admin/hosts/add":        false,
		"POST /admin/hosts/edit/:id":   false,
		"POST /admin/cnames/add":       false,
		"GET /update":                  false,
		"GET /nic/update":              false,
		"GET /v2/update":               false,
		"GET /v3/update":               false,
	}

	for _, route := range e.Routes() {
		key := route.Method + " " + route.Path
		if _, ok := expected[key]; ok {
			expected[key] = true
		}
	}

	for route, registered := range expected {
		if !registered {
			t.Errorf("route %s is not registered", route)
		}
	}
}
