// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package services holds the request handlers of the server, one per route of
// the original, with the checks they perform and the replies they build.
package services

import (
	"chhoto-url/internal/auth"
	"chhoto-url/internal/config"
	"chhoto-url/internal/database"
	"chhoto-url/internal/files"
	"chhoto-url/internal/hits"
	"chhoto-url/internal/httpx"
	"chhoto-url/internal/router"
	"chhoto-url/internal/session"
)

// Server bundles what every handler needs: the configuration, the database,
// the hit counter queue and the session store.
type Server struct {
	Conf    *config.Config
	DB      *database.DB
	Hits    *hits.Queue
	Session *session.Store
}

// New builds the server state the handlers share.
func New(conf *config.Config, db *database.DB, queue *hits.Queue, store *session.Store) *Server {
	return &Server{Conf: conf, DB: db, Hits: queue, Session: store}
}

// serverErrorRes is the reason every server error carries in /api/new and
// /api/expand.
const serverErrorRes = "Something went wrong when adding the link."

// DefaultService answers the requests no route matched, and the ones the file
// service could not serve.
func (s *Server) DefaultService(req *httpx.Request) *httpx.Response {
	return s.error404(req)
}

// Routes builds the router with every service in the order the original
// registers them, which is the order they are matched in. The file services
// come last, so a single segment path reaches the short link handler first.
func (s *Server) Routes() *router.Router {
	rt := router.New(s.DefaultService)
	s.Register(rt)
	if s.Conf.DisableFrontend {
		return rt
	}
	notFound := func(req *httpx.Request) *httpx.Response { return s.error404(req) }
	if s.Conf.CustomLanding != nil {
		rt.Redirect("/admin/manage", "/admin/manage/")
		rt.Mount("/admin/manage/", files.New("./frontend/", "index.html", notFound).Serve)
		rt.Mount("/", files.New(*s.Conf.CustomLanding, "index.html", notFound).Serve)
	} else {
		rt.Mount("/", files.New("./frontend/", "index.html", notFound).Serve)
	}
	return rt
}

// Register adds every route of the application to the router, in the order the
// original registers them, which is the order they are matched in.
func (s *Server) Register(rt *router.Router) {
	rt.Handle(router.MethodsGet, "/{shortlink}", s.linkHandler)
	rt.Handle(router.MethodsPut, "/api/edit", s.editLink)
	rt.Handle(router.MethodsGet, "/api/all", s.getall)
	rt.Handle(router.MethodsGet, "/api/siteurl", s.siteurl)
	rt.Handle(router.MethodsGet, "/api/version", s.version)
	rt.Handle(router.MethodsGet, "/api/getconfig", s.getconfig)
	rt.Handle(router.MethodsPost, "/api/new", s.addLinks)
	rt.Handle(router.MethodsDelete, "/api/del/{shortlink}", s.deleteLink)
	rt.Handle(router.MethodsPost, "/api/login", s.login)
	rt.Handle(router.MethodsDelete, "/api/logout", s.logout)
	rt.Handle(router.MethodsPost, "/api/expand", s.expand)
	rt.Handle(router.MethodsGet, "/api/whoami", s.whoami)
}

// checkAuth classifies the request's authentication, reading the API key header
// and the session cookie the way the original's extractor does.
func (s *Server) checkAuth(req *httpx.Request) (auth.Result, auth.JSONResponse) {
	apiHeader := req.Get("X-API-Key")
	apiHeaderPresent := req.Has("X-API-Key")
	token := ""
	hadSession := false
	if req.Session != nil {
		if v, ok := req.Session.Get(session.TokenKey); ok {
			token = v
			hadSession = true
		}
	}
	return auth.Check(apiHeader, apiHeaderPresent, token, hadSession, s.Conf)
}
