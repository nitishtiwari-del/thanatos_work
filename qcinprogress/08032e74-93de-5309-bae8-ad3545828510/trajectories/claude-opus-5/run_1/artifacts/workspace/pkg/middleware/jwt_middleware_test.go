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

// serve runs a request guarded by the middleware through a gin engine.
func serve(m *middleware.Middleware, authorization string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.GET("/", m.JWTMiddleware(), handler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if authorization != "" {
		req.Header.Set(types.AuthorizationHeaderKey.String(), authorization)
	}

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	return rec
}

func TestJWTMiddleware_MissingAuthorizationHeader(t *testing.T) {
	m, _ := newMiddleware(t)

	nextCalled := false

	rec := serve(m, "", func(c *gin.Context) {
		nextCalled = true
		c.Status(http.StatusOK)
	})

	if nextCalled {
		t.Fatal("next handler should not be called")
	}

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestJWTMiddleware_InvalidToken(t *testing.T) {
	m, _ := newMiddleware(t)

	nextCalled := false

	rec := serve(m, "Bearer invalid-token", func(c *gin.Context) {
		nextCalled = true
		c.Status(http.StatusOK)
	})

	if nextCalled {
		t.Fatal("next handler should not be called")
	}

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestJWTMiddleware_Success(t *testing.T) {
	m, token := newMiddleware(t)

	nextCalled := false

	rec := serve(m, "Bearer "+token, func(c *gin.Context) {
		nextCalled = true

		v, exists := c.Get(types.CredentialDataContextKey.String())
		if !exists {
			t.Error("claims not found in context")

			return
		}

		claims, ok := v.(*jwt.JWTClaims)
		if !ok {
			t.Errorf("unexpected type %T", v)

			return
		}

		if claims.Data.ID != 1 {
			t.Errorf("ID = %d, want 1", claims.Data.ID)
		}

		if claims.Data.ContactValue != "john@example.com" {
			t.Errorf("ContactValue = %s", claims.Data.ContactValue)
		}

		c.Status(http.StatusOK)
	})

	if !nextCalled {
		t.Fatal("next handler should be called")
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}
