// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package handler routes requests and answers them.
package handler

import (
	"os"
	"regexp"
	"strings"

	"github.com/SinTan1729/chhoto-url/backend/internal/auth"
	"github.com/SinTan1729/chhoto-url/backend/internal/config"
	"github.com/SinTan1729/chhoto-url/backend/internal/database"
	"github.com/SinTan1729/chhoto-url/backend/internal/httpd"
	"github.com/SinTan1729/chhoto-url/backend/internal/static"
)

// notFoundPage is served for every unknown path.
const notFoundPage = "./frontend/static/404.html"

// frontendDir holds the dashboard files.
const frontendDir = "./frontend/"

// App holds everything the request handlers need.
type App struct {
	cfg        *config.Config
	db         *database.DB
	hits       chan database.HitUpdate
	sessionKey []byte
	files      []*static.Files
	redirects  map[string]string
}

// ctx carries the state of one request through its handler.
type ctx struct {
	req     *httpd.Request
	session *auth.Session
	param   string
	auth    auth.Result
}

// New builds the application. The returned handler can be served directly.
func New(cfg *config.Config, db *database.DB, hits chan database.HitUpdate) *App {
	app := &App{
		cfg:        cfg,
		db:         db,
		hits:       hits,
		sessionKey: auth.NewKey(),
		redirects:  map[string]string{},
	}
	if !cfg.DisableFrontend {
		if cfg.HasCustomLanding {
			app.redirects["/admin/manage"] = "/admin/manage/"
			app.files = append(app.files,
				static.NewFiles("/admin/manage/", frontendDir, "index.html"),
				static.NewFiles("/", cfg.CustomLandingDirectory, "index.html"))
		} else {
			app.files = append(app.files, static.NewFiles("/", frontendDir, "index.html"))
		}
	}
	return app
}

// route is one registered endpoint.
type route struct {
	method  string
	pattern string
	handler func(*App, *ctx) *httpd.Response
}

// routes are matched in registration order; a route whose method guard fails is
// skipped, so the request falls through to the file service.
var routes = []route{
	{"GET", "/{shortlink}", (*App).linkHandler},
	{"PUT", "/api/edit", (*App).editLink},
	{"GET", "/api/all", (*App).getAll},
	{"GET", "/api/siteurl", (*App).siteURL},
	{"GET", "/api/version", (*App).version},
	{"GET", "/api/getconfig", (*App).getConfig},
	{"POST", "/api/new", (*App).addLinks},
	{"DELETE", "/api/del/{shortlink}", (*App).deleteLink},
	{"POST", "/api/login", (*App).login},
	{"DELETE", "/api/logout", (*App).logout},
	{"POST", "/api/expand", (*App).expand},
	{"GET", "/api/whoami", (*App).whoami},
}

// Handle answers a request, running the same middleware chain as the original.
func (a *App) Handle(req *httpd.Request) *httpd.Response {
	resp := httpd.Compress(req, a.serve)
	if a.cfg.HasCacheControlHeader && !resp.Header.Has("cache-control") {
		resp.Header.Add("cache-control", a.cfg.CacheControlHeader)
	}
	return resp
}

// serve normalises the path, loads the session and dispatches the request.
func (a *App) serve(req *httpd.Request) *httpd.Response {
	session := auth.Load(req, a.sessionKey)
	path := requote(mergeSlashes(req.Path))
	resp := a.dispatch(req, session, path)
	if session.Changed() {
		resp.Header.Add("set-cookie", session.CookieHeader())
	}
	return resp
}

// dispatch finds the service handling the request.
func (a *App) dispatch(req *httpd.Request, session *auth.Session, path string) *httpd.Response {
	for _, r := range routes {
		param, ok := matchPattern(r.pattern, path)
		if !ok || r.method != req.Method {
			continue
		}
		c := &ctx{req: req, session: session, param: param}
		c.auth = auth.Check(req, a.cfg, session)
		return r.handler(a, c)
	}
	if target, ok := a.redirects[path]; ok {
		resp := httpd.NewResponse(307)
		resp.Header.Add("location", target)
		return resp
	}
	for _, files := range a.files {
		tail, ok := files.Match(path)
		if !ok {
			continue
		}
		if resp := files.Serve(req, tail); resp != nil {
			return resp
		}
		break
	}
	return a.notFound(req)
}

// notFound serves the 404 page. Conditional and range headers are honoured
// before the status is replaced, as the original's responder does, and the
// request method is ignored just like its default service does.
func (a *App) notFound(req *httpd.Request) *httpd.Response {
	info, err := os.Stat(notFoundPage)
	if err != nil {
		return static.NotFoundError(err)
	}
	resp, err := static.ServeFile(req, notFoundPage, info)
	if err != nil {
		return static.NotFoundError(err)
	}
	resp.Status = 404
	return resp
}

// matchPattern matches a routing pattern against a path, returning the value of
// the pattern's dynamic segment.
func matchPattern(pattern, path string) (string, bool) {
	prefix, _, dynamic := strings.Cut(pattern, "{")
	if !dynamic {
		return "", pattern == path
	}
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	rest := path[len(prefix):]
	if rest == "" || strings.Contains(rest, "/") {
		return "", false
	}
	return rest, true
}

// multipleSlashes matches the runs of slashes the path normaliser merges.
var multipleSlashes = regexp.MustCompile(`//+`)

// mergeSlashes collapses repeated slashes in a path.
func mergeSlashes(path string) string {
	if path == "" {
		return path
	}
	return multipleSlashes.ReplaceAllString(path, "/")
}

// requote decodes the percent escapes in a path, keeping %, / and + encoded,
// exactly like the original's router does. Invalid UTF-8 is replaced.
func requote(path string) string {
	if !strings.Contains(path, "%") {
		return path
	}
	var out []byte
	for i := 0; i < len(path); i++ {
		if path[i] != '%' || i+2 >= len(path) {
			out = append(out, path[i])
			continue
		}
		hi, ok1 := hexValue(path[i+1])
		lo, ok2 := hexValue(path[i+2])
		if !ok1 || !ok2 {
			out = append(out, path[i])
			continue
		}
		decoded := hi<<4 | lo
		switch decoded {
		case '%', '/', '+':
			// these stay encoded
			out = append(out, path[i], path[i+1], path[i+2])
		default:
			out = append(out, decoded)
		}
		i += 2
	}
	return strings.ToValidUTF8(string(out), "\uFFFD")
}

func hexValue(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}
