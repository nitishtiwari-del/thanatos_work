package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/xesina/golang-gin-realworld-example-app/router/middleware"
	"github.com/xesina/golang-gin-realworld-example-app/utils"
)

const (
	apiPrefix = "/api"
	feedRoute = apiPrefix + "/articles/feed"
)

// guardedPrefix couples a group of routes with the middleware guarding it, so
// that a request addressing an unknown route of the group is still screened by
// that middleware before being reported as not found.
type guardedPrefix struct {
	prefix     string
	middleware gin.HandlerFunc
}

// holds reports whether the group owns the given request path.
func (g guardedPrefix) holds(path string) bool {
	return path == g.prefix || strings.HasPrefix(path, g.prefix+"/")
}

// screen gives the middleware of the group the chance to reject the request and
// reports whether the request may still be answered.
func (g guardedPrefix) screen(c *gin.Context) bool {
	// The middleware writes the response and aborts by itself when the request
	// may not go any further.
	g.middleware(c)
	return !c.IsAborted()
}

// Register mounts the API, and the answers for the requests it does not serve,
// on the given router.
func (h *Handler) Register(r *gin.Engine) {
	jwtMiddleware := middleware.JWT(utils.JWTSecret)
	articlesMiddleware := middleware.JWTWithConfig(
		middleware.JWTConfig{
			Skipper: func(c *gin.Context) bool {
				return c.Request.Method == http.MethodGet && c.FullPath() != feedRoute
			},
			SigningKey: utils.JWTSecret,
		},
	)

	v1 := r.Group(apiPrefix)

	guestUsers := v1.Group("/users")
	guestUsers.POST("", h.SignUp)
	guestUsers.POST("/login", h.Login)

	user := v1.Group("/user", jwtMiddleware)
	user.GET("", h.CurrentUser)
	user.PUT("", h.UpdateUser)

	profiles := v1.Group("/profiles", jwtMiddleware)
	profiles.GET("/:username", h.GetProfile)
	profiles.POST("/:username/follow", h.Follow)
	profiles.DELETE("/:username/follow", h.Unfollow)

	articles := v1.Group("/articles", articlesMiddleware)
	articles.POST("", h.CreateArticle)
	articles.GET("/feed", h.Feed)
	articles.PUT("/:slug", h.UpdateArticle)
	articles.DELETE("/:slug", h.DeleteArticle)
	articles.POST("/:slug/comments", h.AddComment)
	articles.DELETE("/:slug/comments/:id", h.DeleteComment)
	articles.POST("/:slug/favorite", h.Favorite)
	articles.DELETE("/:slug/favorite", h.Unfavorite)
	articles.GET("", h.Articles)
	articles.GET("/:slug", h.GetArticle)
	articles.GET("/:slug/comments", h.GetComments)

	tags := v1.Group("/tags")
	tags.GET("", h.Tags)

	guarded := []guardedPrefix{
		{prefix: user.BasePath(), middleware: jwtMiddleware},
		{prefix: profiles.BasePath(), middleware: jwtMiddleware},
		{prefix: articles.BasePath(), middleware: articlesMiddleware},
	}
	r.NoRoute(notFound(guarded))
	r.NoMethod(methodNotAllowed(guarded))
}

// notFound answers a request whose path no route covers. When the path belongs
// to a guarded group, the middleware of the group screens the request first.
func notFound(guarded []guardedPrefix) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, g := range guarded {
			if g.holds(c.Request.URL.Path) {
				if !g.screen(c) {
					return
				}
				break
			}
		}

		utils.Status(c, http.StatusNotFound)
	}
}

// methodNotAllowed answers a request whose path is only served for other
// methods. A guarded group answers every method addressed to its own path, so
// there the request is reported as not found instead.
func methodNotAllowed(guarded []guardedPrefix) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, g := range guarded {
			if g.prefix != c.Request.URL.Path {
				continue
			}
			if g.screen(c) {
				utils.Status(c, http.StatusNotFound)
			}
			return
		}

		utils.Status(c, http.StatusMethodNotAllowed)
	}
}
