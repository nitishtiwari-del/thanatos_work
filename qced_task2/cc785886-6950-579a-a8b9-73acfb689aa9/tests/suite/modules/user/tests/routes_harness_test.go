package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Caknoooo/go-gin-clean-starter/config"
	"github.com/Caknoooo/go-gin-clean-starter/middlewares"
	auth "github.com/Caknoooo/go-gin-clean-starter/modules/auth"
	authController "github.com/Caknoooo/go-gin-clean-starter/modules/auth/controller"
	authRepo "github.com/Caknoooo/go-gin-clean-starter/modules/auth/repository"
	authService "github.com/Caknoooo/go-gin-clean-starter/modules/auth/service"
	user "github.com/Caknoooo/go-gin-clean-starter/modules/user"
	userController "github.com/Caknoooo/go-gin-clean-starter/modules/user/controller"
	userRepo "github.com/Caknoooo/go-gin-clean-starter/modules/user/repository"
	userService "github.com/Caknoooo/go-gin-clean-starter/modules/user/service"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/constants"
	"github.com/Caknoooo/go-gin-clean-starter/pkg/httpx"
	"github.com/samber/do"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// The seeded rows the router tests read back. The identifiers are fixed
// because the listing endpoint sorts by "id asc" and the assertions depend on
// the resulting order.
const (
	seededUserID  = "a43d74a9-fd74-4f70-a972-480ecc8c46c9"
	seededAdminID = "b6d6a269-32d4-4e9e-af40-d6424ea3f412"
)

// newTestRouter assembles the same object graph cmd/main.go builds, but over
// an in-memory SQLite database instead of PostgreSQL so the suite needs no
// backing service. The users table is created with raw SQL rather than
// AutoMigrate because entities.User declares default:uuid_generate_v4(), a
// PostgreSQL-only function SQLite cannot compile.
func newTestRouter(t *testing.T) *httpx.Router {
	t.Helper()

	injector := do.New()
	db := config.SetUpInMemoryDatabase()
	seedSQLite(t, db)

	do.ProvideNamed(injector, constants.DB, func(i *do.Injector) (*gorm.DB, error) {
		return db, nil
	})
	do.ProvideNamed(injector, constants.JWTService, func(i *do.Injector) (authService.JWTService, error) {
		return authService.NewJWTService(), nil
	})

	jwtService := do.MustInvokeNamed[authService.JWTService](injector, constants.JWTService)
	userRepository := userRepo.NewUserRepository(db)
	refreshTokenRepository := authRepo.NewRefreshTokenRepository(db)

	us := userService.NewUserService(userRepository, db)
	as := authService.NewAuthService(userRepository, refreshTokenRepository, jwtService, db)

	do.Provide(injector, func(i *do.Injector) (userController.UserController, error) {
		return userController.NewUserController(i, us), nil
	})
	do.Provide(injector, func(i *do.Injector) (authController.AuthController, error) {
		return authController.NewAuthController(i, as), nil
	})

	server := httpx.NewServer()
	server.Use(middlewares.CORSMiddleware())
	user.RegisterRoutes(server, injector)
	auth.RegisterRoutes(server, injector)
	httpx.Static(server, "/assets", "./assets")

	return server
}

func seedSQLite(t *testing.T, db *gorm.DB) {
	t.Helper()

	require.NoError(t, db.Exec(`CREATE TABLE users (
		id text primary key,
		name text,
		email text,
		telp_number text,
		password text,
		role text,
		image_url text,
		is_verified numeric,
		created_at datetime,
		updated_at datetime
	)`).Error)

	insert := `INSERT INTO users (id, name, email, telp_number, password, role, image_url, is_verified, created_at, updated_at)
		VALUES (?, ?, ?, ?, '', ?, '', 1, '2024-01-01 00:00:00', '2024-01-01 00:00:00')`
	require.NoError(t, db.Exec(insert, seededUserID, "user", "user1234@gmail.com", "08123456789", "user").Error)
	require.NoError(t, db.Exec(insert, seededAdminID, "admin", "admin1234@gmail.com", "08123456789", "admin").Error)
}

// newTestToken mints an access token against the same JWT service the router
// validates with, so the credential can never be stale.
func newTestToken(t *testing.T, userID string) string {
	t.Helper()
	token := authService.NewJWTService().GenerateAccessToken(userID, "user")
	require.NotEmpty(t, token)
	return token
}

type response struct {
	status int
	header http.Header
	body   string
}

func do_(t *testing.T, server *httpx.Router, method, target string, body string, headers map[string]string) response {
	t.Helper()

	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}

	req := httptest.NewRequest(method, target, reader)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	return response{
		status: rec.Code,
		header: rec.Header(),
		body:   rec.Body.String(),
	}
}

// corsHeaders are the four headers middlewares.CORSMiddleware sets on every
// response it forwards.
var corsHeaders = map[string]string{
	"Access-Control-Allow-Origin":      "*",
	"Access-Control-Allow-Credentials": "true",
	"Access-Control-Allow-Headers":     "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With",
	"Access-Control-Allow-Methods":     "POST, HEAD, PATCH, OPTIONS, GET, PUT, DELETE",
}

func requireCORS(t *testing.T, h http.Header) {
	t.Helper()
	for name, want := range corsHeaders {
		require.Equal(t, want, h.Get(name), "header %s", name)
	}
}

func requireNoCORS(t *testing.T, h http.Header) {
	t.Helper()
	for name := range corsHeaders {
		require.Empty(t, h.Get(name), "header %s", name)
	}
}
