package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/benjaminbear/docker-ddns-server/dyndns/model"
	"github.com/gin-gonic/gin"
)

// newUpdateTestContext creates a context for the update handler with the given host
// and query string.
func newUpdateTestContext(t *testing.T, host *model.Host, query string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/update?"+query, nil)
	if host != nil {
		c.Set("updateHost", host)
	}

	return c, w
}

func TestUpdateIPAnswersBadauthWithoutAuthenticatedHost(t *testing.T) {
	h := newTestHandler(t)

	c, w := newUpdateTestContext(t, nil, "hostname=myhost.example.com&myip=1.2.3.4")
	h.UpdateIP(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d but got %d", http.StatusBadRequest, w.Code)
	}
	if w.Body.String() != "badauth\n" {
		t.Fatalf("Expected body \"badauth\\n\" but got %q", w.Body.String())
	}
}

func TestUpdateIPAnswersBadrequestWithoutCallerIP(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	c, w := newUpdateTestContext(t, host, "hostname=myhost.example.com&myip=1.2.3.4")
	c.Request.RemoteAddr = "no-port-in-address"
	h.UpdateIP(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d but got %d", http.StatusBadRequest, w.Code)
	}
	if w.Body.String() != "badrequest\n" {
		t.Fatalf("Expected body \"badrequest\\n\" but got %q", w.Body.String())
	}

	logEntry := &model.Log{}
	if err := h.DB.Preload("Host").Where(&model.Log{HostID: host.ID}).First(logEntry).Error; err != nil {
		t.Fatalf("Expected a log entry for the request but got: %v", err)
	}
	if logEntry.Message != "Bad Request: Unable to get caller IP" {
		t.Fatalf("Expected the caller ip error to be logged but got: %q", logEntry.Message)
	}
	if logEntry.SentIP != "1.2.3.4" {
		t.Fatalf("Expected the sent ip to be logged but got: %q", logEntry.SentIP)
	}
}

func TestUpdateIPAnswersNotfqdnOnHostnameMismatch(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	c, w := newUpdateTestContext(t, host, "hostname=otherhost.example.com&myip=1.2.3.4")
	h.UpdateIP(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d but got %d", http.StatusBadRequest, w.Code)
	}
	if w.Body.String() != "notfqdn\n" {
		t.Fatalf("Expected body \"notfqdn\\n\" but got %q", w.Body.String())
	}

	logEntry := &model.Log{}
	if err := h.DB.Where(&model.Log{HostID: host.ID}).First(logEntry).Error; err != nil {
		t.Fatalf("Expected a log entry for the request but got: %v", err)
	}
	if logEntry.Message != "Hostname or combination of authenticated user and hostname is invalid" {
		t.Fatalf("Expected the hostname error to be logged but got: %q", logEntry.Message)
	}
}

func TestUpdateIPAnswersBadrequestOnInvalidIps(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	// neither the sent ip nor the caller ip is a valid ip address
	c, w := newUpdateTestContext(t, host, "hostname=myhost.example.com&myip=no-ip")
	c.Request.RemoteAddr = "999.999.999.999:1234"
	h.UpdateIP(c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status %d but got %d", http.StatusBadRequest, w.Code)
	}
	if w.Body.String() != "badrequest\n" {
		t.Fatalf("Expected body \"badrequest\\n\" but got %q", w.Body.String())
	}

	logEntry := &model.Log{}
	if err := h.DB.Where(&model.Log{HostID: host.ID}).First(logEntry).Error; err != nil {
		t.Fatalf("Expected a log entry for the request but got: %v", err)
	}
	if logEntry.Message != "Bad Request: Sent IP is invalid" {
		t.Fatalf("Expected the ip error to be logged but got: %q", logEntry.Message)
	}
}
