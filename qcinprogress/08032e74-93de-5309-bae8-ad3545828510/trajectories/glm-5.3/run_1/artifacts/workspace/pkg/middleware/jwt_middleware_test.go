package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DoWithLogic/golang-clean-architecture/pkg/jwt"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/middleware"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/redis"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/types"
	"github.com/alicebob/miniredis"
	"github.com/gin-gonic/gin"
)

func newMiddleware(t *testing.T) (*middleware.Middleware, string) {
	t.Helper()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()

	cfg := redis.RedisConfig{Addr: mr.Addr()}

	jwtFactory := jwt.NewJWTFactory(
		jwt.JWTConfig{
			Key:             "secret-key",
			ExpiredInSecond: 3600,
		},
		redis.NewRedisManager(redis.NewRedisClient(t.Context(), cfg)),
	)

	token, err := jwtFactory.CreateJWT(&jwt.JWTClaims{
		Data: &jwt.Data{
			ID:           1,
			ContactType:  types.CONTACT_TYPE_EMAIL,
			ContactValue: "john@example.com",
		},
	})
	if err != nil {
		t.Fatalf("CreateJWT() error = %v", err)
	}

	return middleware.New(jwtFactory), token
}

// newRouter builds a gin engine whose only route is guarded by the middleware
// and whose handler records that it was reached.
func newRouter(m *middleware.Middleware) (*gin.Engine, *bool) {
	gin.SetMode(gin.TestMode)

	nextCalled := false

	router := gin.New()
	router.Use(m.JWTMiddleware())
	router.GET("/", func(c *gin.Context) {
		nextCalled = true

		v := c.MustGet(types.CredentialDataContextKey.String())
		claims, ok := v.(*jwt.JWTClaims)
		if !ok {
			c.String(http.StatusInternalServerError, "unexpected type %T", v)
			return
		}

		if claims.Data.ID != 1 {
			c.String(http.StatusInternalServerError, "ID = %d, want 1", claims.Data.ID)
			return
		}

		if claims.Data.ContactValue != "john@example.com" {
			c.String(http.StatusInternalServerError, "ContactValue = %s", claims.Data.ContactValue)
			return
		}

		c.Status(http.StatusOK)
	})

	return router, &nextCalled
}

func TestJWTMiddleware_MissingAuthorizationHeader(t *testing.T) {
	m, _ := newMiddleware(t)

	router, nextCalled := newRouter(m)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if *nextCalled {
		t.Fatal("next handler should not be called")
	}

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestJWTMiddleware_InvalidToken(t *testing.T) {
	m, _ := newMiddleware(t)

	router, nextCalled := newRouter(m)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(types.AuthorizationHeaderKey.String(), "Bearer invalid-token")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if *nextCalled {
		t.Fatal("next handler should not be called")
	}

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestJWTMiddleware_Success(t *testing.T) {
	m, token := newMiddleware(t)

	router, nextCalled := newRouter(m)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(types.AuthorizationHeaderKey.String(), "Bearer "+token)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if !*nextCalled {
		t.Fatal("next handler should be called")
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestJWTMiddleware_StoresClaimsInContext(t *testing.T) {
	m, token := newMiddleware(t)

	router, _ := newRouter(m)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set(types.AuthorizationHeaderKey.String(), "Bearer "+token)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
