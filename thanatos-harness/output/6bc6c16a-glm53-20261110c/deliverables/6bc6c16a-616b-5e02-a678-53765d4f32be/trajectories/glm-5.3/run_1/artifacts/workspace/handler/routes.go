package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xesina/golang-gin-realworld-example-app/router"
	"github.com/xesina/golang-gin-realworld-example-app/router/middleware"
	"github.com/xesina/golang-gin-realworld-example-app/utils"
)

// routeMethods lists every HTTP method the API's authenticated routes answer.
// Requests that reach such a route without a handler of their own still pass
// through the route's middleware, so they are answered by a middleware-wrapped
// not-found response for every method but the ones the route handles itself.
var routeMethods = []string{
	http.MethodConnect,
	http.MethodDelete,
	http.MethodGet,
	http.MethodHead,
	http.MethodOptions,
	http.MethodPatch,
	http.MethodPost,
	"PROPFIND",
	http.MethodPut,
	http.MethodTrace,
	"REPORT",
}

// registerUnanswered registers the group middleware around the not-found
// response for every method of g the group does not answer itself.
func registerUnanswered(g *gin.RouterGroup, path string, answered ...string) {
	for _, m := range routeMethods {
		if isAnswered(answered, m) {
			continue
		}
		g.Handle(m, path, router.NotFound)
	}
}

func isAnswered(answered []string, method string) bool {
	for _, m := range answered {
		if m == method {
			return true
		}
	}
	return false
}

func (h *Handler) Register(v1 *gin.RouterGroup) {
	jwtMiddleware := middleware.JWT(utils.JWTSecret)
	guestUsers := v1.Group("/users")
	guestUsers.POST("", h.SignUp)
	guestUsers.POST("/login", h.Login)

	user := v1.Group("/user", jwtMiddleware)
	user.GET("", h.CurrentUser)
	user.PUT("", h.UpdateUser)
	registerUnanswered(user, "", http.MethodGet, http.MethodPut)
	registerUnanswered(user, "/*any")

	profiles := v1.Group("/profiles", jwtMiddleware)
	profiles.GET("/:username", h.GetProfile)
	profiles.POST("/:username/follow", h.Follow)
	profiles.DELETE("/:username/follow", h.Unfollow)
	registerUnanswered(profiles, "")

	articles := v1.Group("/articles", middleware.JWTWithConfig(
		middleware.JWTConfig{
			Skipper: func(c *gin.Context) bool {
				if c.Request.Method == http.MethodGet && c.FullPath() != "/api/articles/feed" {
					return true
				}
				return false
			},
			SigningKey: utils.JWTSecret,
		},
	))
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
	registerUnanswered(articles, "", http.MethodGet, http.MethodPost)

	tags := v1.Group("/tags")
	tags.GET("", h.Tags)
}
