package main

import (
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/benjaminbear/docker-ddns-server/dyndns/handler"
	"github.com/foolin/goview"
	"github.com/foolin/goview/supports/ginview"
	"github.com/gin-gonic/gin"
)

// setupRouter creates a new gin engine with the renderer, the middleware
// and all routes the dyndns server serves registered.
func setupRouter(h *handler.Handler, authAdmin bool) *gin.Engine {
	// Set new instance
	r := gin.New()

	// Set logger and recovery middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Set Renderer
	r.HTMLRender = ginview.New(goview.Config{
		Root:      "views",
		Master:    "layouts/master",
		Extension: ".html",
		Funcs: template.FuncMap{
			"year": func() string {
				return time.Now().Format("2006")
			},
		},
		DisableCache: true,
	})

	// Set Statics
	r.Static("/static", "static")

	// Health-check
	r.GET("/ping", func(c *gin.Context) {
		u := &handler.Error{
			Message: "OK",
		}
		c.JSON(http.StatusOK, u)
	})

	// UI Routes
	r.GET("/", func(c *gin.Context) {
		//redirect to admin
		redirect(c, http.StatusMovedPermanently, "./admin/")
	})

	groupAdmin := r.Group("/admin")
	if authAdmin {
		groupAdmin.Use(h.BasicAuthAdmin())
	}

	groupAdmin.GET("/", h.ListHosts)
	groupAdmin.GET("/hosts", h.ListHosts)
	groupAdmin.GET("/hosts/add", h.AddHost)
	groupAdmin.GET("/hosts/edit/:id", h.EditHost)
	groupAdmin.GET("/hosts/delete/:id", h.DeleteHost)
	groupAdmin.GET("/cnames", h.ListCNames)
	groupAdmin.GET("/cnames/add", h.AddCName)
	groupAdmin.GET("/cnames/delete/:id", h.DeleteCName)
	groupAdmin.GET("/logs", h.ShowLogs)
	groupAdmin.GET("/logs/host/:id", h.ShowHostLogs)

	// Rest Routes
	groupAdmin.POST("/hosts/add", h.CreateHost)
	groupAdmin.POST("/hosts/edit/:id", h.UpdateHost)
	groupAdmin.POST("/cnames/add", h.CreateCName)

	//redirect to logout
	groupAdmin.GET("/logout", func(c *gin.Context) {
		// either custom url
		if len(h.LogoutUrl) > 0 {
			redirect(c, http.StatusFound, h.LogoutUrl)
			return
		}
		// or standard url
		redirect(c, http.StatusFound, "../")
	})

	// dyndns compatible api
	// (avoid breaking changes and create groups for each update endpoint)
	updateRoute := r.Group("/update", h.BasicAuthUpdate())
	updateRoute.GET("", h.UpdateIP)
	nicRoute := r.Group("/nic", h.BasicAuthUpdate())
	nicRoute.GET("/update", h.UpdateIP)
	v2Route := r.Group("/v2", h.BasicAuthUpdate())
	v2Route.GET("/update", h.UpdateIP)
	v3Route := r.Group("/v3", h.BasicAuthUpdate())
	v3Route.GET("/update", h.UpdateIP)

	// every path that matches no route redirects to the admin site
	r.NoRoute(func(c *gin.Context) {
		//redirect to admin
		redirect(c, http.StatusMovedPermanently, "./admin/")
	})

	return r
}

// redirect answers with a redirect to the given url.
// The Location header is set to the url verbatim, because gin's c.Redirect
// rewrites relative urls into absolute ones and appends a html body.
func redirect(c *gin.Context, code int, url string) {
	c.Header("Location", url)
	c.AbortWithStatus(code)
}

func main() {
	// Initialize handler
	h := &handler.Handler{}

	// Database connection
	if err := h.InitDB(); err != nil {
		log.Fatal(err)
	}

	authAdmin, err := h.ParseEnvs()
	if err != nil {
		log.Fatal(err)
	}

	// Set Router and start server
	r := setupRouter(h, authAdmin)
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
