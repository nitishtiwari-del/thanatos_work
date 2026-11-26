package handler

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/benjaminbear/docker-ddns-server/dyndns/model"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// newTestHandler creates a handler with a temporary database.
func newTestHandler(t *testing.T) *Handler {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "test.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	if err := db.AutoMigrate(&model.Host{}, &model.CName{}, &model.Log{}); err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	return &Handler{DB: db, AuthAdmin: true, Title: "Test Title", Config: Envs{Domains: []string{"example.com"}}}
}

func TestCustomValidatorValidatesStruct(t *testing.T) {
	cv := &CustomValidator{Validator: validator.New()}

	if err := cv.Validate(&model.Host{Hostname: "host", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}); err != nil {
		t.Fatalf("Expected the host to be valid but got error: %v", err)
	}

	err := cv.Validate(&model.Host{Domain: "example.com", UserName: "user", Password: "password"})
	if err == nil {
		t.Fatal("Expected the host without hostname to be invalid but it was not")
	}
}

func TestValidateUsesValidateTags(t *testing.T) {
	h := &Handler{}

	if err := h.Validate(&model.Host{Hostname: "host", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}); err != nil {
		t.Fatalf("Expected the host to be valid but got error: %v", err)
	}

	err := h.Validate(&model.Host{Hostname: "host", Domain: "example.com", Ttl: 10, UserName: "user", Password: "password"})
	if err == nil {
		t.Fatal("Expected the host with a too small ttl to be invalid but it was not")
	}
	if !strings.Contains(err.Error(), "Ttl") {
		t.Fatalf("Expected the error to name the invalid field but got: %v", err)
	}
}

func TestDateEqual(t *testing.T) {
	now := time.Now()
	if !DateEqual(now, now.Add(time.Hour)) {
		t.Fatal("Expected two times on the same day to be equal but they were not")
	}
	if DateEqual(now, now.AddDate(0, 0, 1)) {
		t.Fatal("Expected two times on different days not to be equal but they were")
	}
}

func TestClearLogsDeletesOldEntries(t *testing.T) {
	h := newTestHandler(t)

	oldLog := &model.Log{Status: true, Message: "old"}
	if err := h.CreateLogEntry(oldLog); err != nil {
		t.Fatalf("Failed to create the old log entry: %v", err)
	}
	freshLog := &model.Log{Status: true, Message: "fresh"}
	if err := h.CreateLogEntry(freshLog); err != nil {
		t.Fatalf("Failed to create the fresh log entry: %v", err)
	}

	if err := h.DB.Exec("UPDATE logs SET created_at = datetime('now', '-2 days') WHERE id = ?", oldLog.ID).Error; err != nil {
		t.Fatalf("Failed to age the old log entry: %v", err)
	}

	h.ClearInterval = 1
	h.ClearLogs()

	logs := new([]model.Log)
	if err := h.DB.Find(logs).Error; err != nil {
		t.Fatalf("Failed to fetch the log entries: %v", err)
	}
	if len(*logs) != 1 || (*logs)[0].ID != freshLog.ID {
		t.Fatalf("Expected only the fresh log entry to be left but got: %v", *logs)
	}
	if h.LastClearedLogs.IsZero() {
		t.Fatal("Expected the last cleared date to be set after clearing the logs")
	}
}

func TestAuthenticateUpdate(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/update?hostname=myhost.example.com", nil)

	ok, err := h.AuthenticateUpdate("user", "password", c)
	if err != nil {
		t.Fatalf("Expected no error but got: %v", err)
	}
	if !ok {
		t.Fatal("Expected the host credentials to authenticate the update request")
	}

	updateHost, exists := c.Get("updateHost")
	if !exists {
		t.Fatal("Expected the authenticated host to be stored in the request context")
	}
	if updateHost.(*model.Host).ID != host.ID {
		t.Fatalf("Expected the authenticated host %d to be stored in the request context but got: %v", host.ID, updateHost)
	}
}

func TestAuthenticateUpdateRejectsInvalidRequests(t *testing.T) {
	h := newTestHandler(t)
	host := &model.Host{Hostname: "myhost", Domain: "example.com", Ttl: 60, UserName: "user", Password: "password"}
	if err := h.DB.Create(host).Error; err != nil {
		t.Fatalf("Failed to create the host: %v", err)
	}

	tests := map[string]struct {
		username string
		password string
		hostname string
	}{
		"hostname without dot":     {"user", "password", "myhost"},
		"unknown hostname":         {"user", "password", "other.example.com"},
		"unknown user":             {"other", "password", "myhost.example.com"},
		"wrong password":           {"user", "wrong", "myhost.example.com"},
		"hostname of another user": {"user", "password", "myhost.other.com"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodGet, "/update?hostname="+tc.hostname, nil)

			ok, err := h.AuthenticateUpdate(tc.username, tc.password, c)
			if err != nil {
				t.Fatalf("Expected no error but got: %v", err)
			}
			if ok {
				t.Fatalf("Expected the request with %s not to authenticate", name)
			}
		})
	}
}

func TestAuthenticateAdmin(t *testing.T) {
	h := newTestHandler(t)
	h.Config.AdminLogin = "admin:admin-test-password"

	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/admin/hosts", nil)

	ok, err := h.AuthenticateAdmin("admin", "admin-test-password", c)
	if err != nil {
		t.Fatalf("Expected no error but got: %v", err)
	}
	if !ok || !h.AuthAdmin {
		t.Fatal("Expected the admin credentials to grant admin rights")
	}

	ok, err = h.AuthenticateAdmin("admin", "wrong", c)
	if err != nil {
		t.Fatalf("Expected no error but got: %v", err)
	}
	if ok || h.AuthAdmin {
		t.Fatal("Expected wrong admin credentials to revoke admin rights")
	}
}
