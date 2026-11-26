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

// setupRouter creates the gin engine, sets the renderer, the static file
// server and registers all routes of the dyndns server.
func setupRouter(h *handler.Handler, authAdmin bool) *gin.Engine {
	// Set new instance
	e := gin.New()

	e.Use(gin.Logger(), gin.Recovery())

	// Unknown paths are redirected to the admin ui, so a path that only
	// differs in its trailing slash must not be redirected to itself.
	e.RedirectTrailingSlash = false

	// Set Renderer
	e.HTMLRender = ginview.New(goview.Config{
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
	e.Static("/static", "static")

	// UI Routes
	e.GET("/", redirectAdmin)
	// redirect to admin
	e.NoRoute(redirectAdmin)

	groupAdmin := e.Group("/admin")
	if authAdmin {
		groupAdmin.Use(h.BasicAuthAdmin())
	}

	groupAdmin.GET("/", h.ListHosts)
	groupAdmin.GET("/hosts/add", h.AddHost)
	groupAdmin.GET("/hosts/edit/:id", h.EditHost)
	groupAdmin.GET("/hosts", h.ListHosts)
	groupAdmin.GET("/cnames/add", h.AddCName)
	groupAdmin.GET("/cnames", h.ListCNames)
	groupAdmin.GET("/logs", h.ShowLogs)
	groupAdmin.GET("/logs/host/:id", h.ShowHostLogs)

	// Rest Routes
	groupAdmin.POST("/hosts/add", h.CreateHost)
	groupAdmin.POST("/hosts/edit/:id", h.UpdateHost)
	groupAdmin.GET("/hosts/delete/:id", h.DeleteHost)
	// redirect to logout
	groupAdmin.GET("/logout", func(c *gin.Context) {
		// either custom url
		if len(h.LogoutUrl) > 0 {
			redirect(c, http.StatusFound, h.LogoutUrl)
			return
		}
		// or standard url
		redirect(c, http.StatusFound, "../")
	})
	groupAdmin.POST("/cnames/add", h.CreateCName)
	groupAdmin.GET("/cnames/delete/:id", h.DeleteCName)

	// dyndns compatible api
	// (avoid breaking changes and keep an endpoint for every update path)
	groupUpdate := e.Group("", h.BasicAuthUpdate())
	groupUpdate.GET("/update", h.UpdateIP)
	groupUpdate.GET("/nic/update", h.UpdateIP)
	groupUpdate.GET("/v2/update", h.UpdateIP)
	groupUpdate.GET("/v3/update", h.UpdateIP)

	// health-check
	e.GET("/ping", func(c *gin.Context) {
		u := &handler.Error{
			Message: "OK",
		}
		c.JSON(http.StatusOK, u)
	})

	return e
}

// redirectAdmin redirects the caller to the admin ui.
func redirectAdmin(c *gin.Context) {
	redirect(c, http.StatusMovedPermanently, "./admin/")
}

// redirect answers with the given status code and location.
// The location is written verbatim, whereas gin's Redirect hands the request
// over to net/http, which expands a relative location into an absolute url
// and appends an html body to the answer.
func redirect(c *gin.Context, code int, location string) {
	c.Header("Location", location)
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

	// Start server
	log.Fatal(setupRouter(h, authAdmin).Run(":8080"))
}
