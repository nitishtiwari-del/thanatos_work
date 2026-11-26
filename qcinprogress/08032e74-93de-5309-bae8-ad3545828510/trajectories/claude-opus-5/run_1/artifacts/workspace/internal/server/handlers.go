package server

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	userV1 "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/delivery/http/v1"
	userRepository "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/repository"
	userUseCase "github.com/DoWithLogic/golang-clean-architecture/internal/app/users/usecase"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/app_gin"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/encryptions"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/httperror"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/jwt"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/logging"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/middleware"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/observability"
	"github.com/DoWithLogic/golang-clean-architecture/pkg/redis"
	"github.com/gin-gonic/gin"
)

const (
	// swaggerDocFile is the file name the API definition is served under.
	swaggerDocFile = "doc.json"

	// swaggerDocPath is the path of the API definition on disk.
	swaggerDocPath = "docs/swagger.json"

	headerContentType        = "Content-Type"
	mimeApplicationJSON      = "application/json"
	mimeTextPlainCharsetUTF8 = "text/plain; charset=UTF-8"
)

type routeMapper interface {
	MapRoutes(api *app_gin.RouterGroup, mw *middleware.Middleware)
}

func (s *Server) setup() error {
	s.setupMiddleware()

	api := s.engine.Group("/api/v1")

	s.registerUtilityRoutes(api)

	middleware, handlers := s.buildHandlers()

	for _, handler := range handlers {
		handler.MapRoutes(api, middleware)
	}

	return nil
}

func (s *Server) setupMiddleware() {
	logger := observability.NewZeroLogHook().Z()
	s.engine.Use(logging.Middleware(logging.WithLogger(logger), logging.WithMaskedKeys("password", "token")))
}

func (s *Server) registerUtilityRoutes(api *app_gin.RouterGroup) {
	api.GET("/ping", s.ping)
	api.GET("/swagger/*any", s.swagger)
}

func (s *Server) ping(c *gin.Context) {
	c.Writer.Header().Set(headerContentType, mimeTextPlainCharsetUTF8)
	c.Status(http.StatusOK)

	if _, err := c.Writer.WriteString("Hello World 👋"); err != nil {
		c.Error(err) // the response is already being written
	}
}

// swagger serves the API definition and the Swagger UI. Gin does not allow a
// static route next to a catch-all route on the same path segment, so the API
// definition is dispatched here instead of being registered on its own route.
func (s *Server) swagger(c *gin.Context) {
	if c.Param("any") == "/"+swaggerDocFile {
		s.swaggerDoc(c)

		return
	}

	swaggerUI(c)
}

func (s *Server) swaggerDoc(c *gin.Context) {
	data, err := os.ReadFile(swaggerDocPath)
	if err != nil {
		c.Error(httperror.NewHTTPError(http.StatusInternalServerError, "failed to read swagger document")) // the error is rendered once the chain unwinds

		return
	}

	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		c.Error(httperror.NewHTTPError(http.StatusInternalServerError, "failed to parse swagger document")) // the error is rendered once the chain unwinds

		return
	}

	doc["host"] = s.cfg.App.Host
	doc["schemes"] = strings.Split(s.cfg.App.Scheme, ",")

	body, err := json.Marshal(doc)
	if err != nil {
		c.Error(httperror.NewHTTPError(http.StatusInternalServerError, "failed to generate swagger document")) // the error is rendered once the chain unwinds

		return
	}

	c.Writer.Header().Set(headerContentType, mimeApplicationJSON)
	c.Status(http.StatusOK)

	if _, err := c.Writer.Write(body); err != nil {
		c.Error(err) // the response is already being written
	}
}

func (s *Server) buildHandlers() (*middleware.Middleware, []routeMapper) {
	redisManager := redis.NewRedisManager(nil)

	jwtFactory := jwt.NewJWTFactory(s.cfg.JWT, redisManager)
	crypto := encryptions.NewCrypto(s.cfg.Authentication.Key)

	mw := middleware.New(jwtFactory)

	userRepo := userRepository.NewRepository(s.db)

	userUC := userUseCase.NewUseCase(userUseCase.Dependencies{
		Repositories: userUseCase.Repositories{
			Repo: userRepo,
		},
		Pkgs: userUseCase.Pkgs{
			AppJwt: jwtFactory,
			Crypto: crypto,
		},
	})

	handlers := []routeMapper{
		userV1.NewHandlers(userUC),
	}

	return mw, handlers
}
