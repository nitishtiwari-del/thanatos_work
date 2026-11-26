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

// newTestRouter mirrors the object graph cmd/main.go builds, over an in-memory
// SQLite database so the suite needs no backing service. The tables are created
// with raw SQL because entities.User declares default:uuid_generate_v4(), which
// only PostgreSQL can compile.
func newTestRouter(t *testing.T) *httpx.Router {
	t.Helper()

	injector := do.New()
	db := config.SetUpInMemoryDatabase()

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
	require.NoError(t, db.Exec(`CREATE TABLE refresh_tokens (
		id text primary key,
		user_id text,
		token text,
		expires_at datetime,
		created_at datetime,
		updated_at datetime
	)`).Error)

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

type response struct {
	status int
	header http.Header
	body   string
}

func newRequest(method, target, contentType, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return req
}

func serve(server *httpx.Router, req *http.Request) response {
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	return response{status: rec.Code, header: rec.Header(), body: rec.Body.String()}
}

func post(t *testing.T, server *httpx.Router, target, contentType, body string) response {
	t.Helper()
	return serve(server, newRequest(http.MethodPost, target, contentType, body))
}
