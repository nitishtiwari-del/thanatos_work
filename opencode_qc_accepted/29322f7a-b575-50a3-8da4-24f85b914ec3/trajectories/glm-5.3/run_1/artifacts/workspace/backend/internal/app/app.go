// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Package app wires the configuration, the database, the session store and
// the request handlers into the server's middleware chain and router.
package app

import (
	"database/sql"
	"os"
	"strings"

	"chhoto-url/internal/config"
	"chhoto-url/internal/database"
	"chhoto-url/internal/httpx"
)

// App holds the long-lived server state.
type App struct {
	conf        *config.Config
	db          *sql.DB
	reader      *sql.DB
	hits        chan database.HitUpdate
	sessions    *sessionStore
	frontend    *filesService
	landing     *filesService
	hasLanding  bool
	frontendDir string
}

// New creates the application: it opens and initializes the database and the
// session store. The caller must ensure the background workers are started.
func New(conf *config.Config) (*App, error) {
	db, err := database.Open(conf.DBLocation)
	if err != nil {
		return nil, err
	}
	database.Init(db, conf.DBLocation, conf.UseWALMode, conf.EnsureACID)

	reader, err := database.OpenReadOnly(conf.DBLocation)
	if err != nil {
		_ = db.Close()
		return nil, err
	}

	a := &App{
		conf:     conf,
		db:       db,
		reader:   reader,
		hits:     make(chan database.HitUpdate, 1024),
		sessions: newSessionStore(),
	}
	if !conf.DisableFrontend {
		a.frontend = &filesService{root: "frontend", indexFile: "index.html"}
	}
	if conf.HasCustomLanding {
		a.landing = &filesService{root: conf.CustomLandingDirectory, indexFile: "index.html"}
		a.hasLanding = true
	}
	return a, nil
}

// Close releases the application's resources.
func (a *App) Close() {
	if a.reader != nil {
		_ = a.reader.Close()
	}
	if a.db != nil {
		_ = a.db.Close()
	}
}

// request is one incoming HTTP request together with the per-request state
// the handlers need.
type request struct {
	http    *httpx.Request
	session *session
	auth    auth
	// bodyConsumed reports whether the handler read the whole payload.
	bodyConsumed bool
}

// response is what a handler produced, before the outer middlewares run.
type response struct {
	http *httpx.Response
}

// Handle processes one request through the middleware chain and the router.
// The returned response is complete except for the connection management
// headers, which the HTTP layer adds.
func (a *App) Handle(req *httpx.Request) *httpx.Response {
	// NormalizePath: merge runs of slashes.
	req.Path = normalizePath(req.Path)

	// Session middleware: load the session for this request.
	r := &request{http: req}
	r.session = a.loadSession(r)

	// The Auth extractor resolves the authentication state.
	r.auth = a.authorize(r, r.session)

	resp := a.dispatch(r)

	// DefaultHeaders: the cache control header, when configured, is added
	// to every response.
	if a.conf.CacheControlHeader != "" {
		if resp.HTTPHeader().Get("cache-control") == "" {
			resp.HTTPHeader().Add("cache-control", a.conf.CacheControlHeader)
		}
	}

	// Session middleware: store a modified session.
	a.applySession(resp, r.session)

	// Compress middleware: negotiate an encoding for compressible
	// responses.
	a.compress(resp, req)

	return resp.http
}

// dispatch routes a request to a handler, in the order the original
// registers its routes.
func (a *App) dispatch(r *request) *response {
	req := r.http

	// Shortlink redirects: a single path segment, GET or HEAD.
	if countSegments(req.Path) == 1 && (req.Method == "GET" || req.Method == "HEAD") {
		shortlink := strings.TrimPrefix(req.Path, "/")
		return a.linkHandler(r, shortlink)
	}

	switch {
	case req.Method == "PUT" && req.Path == "/api/edit":
		return a.editLink(r)
	case req.Method == "GET" && req.Path == "/api/all":
		return a.getAll(r)
	case req.Method == "GET" && req.Path == "/api/siteurl":
		return a.siteURL(r)
	case req.Method == "GET" && req.Path == "/api/version":
		return plainText(200, "Chhoto URL v"+config.Version)
	case req.Method == "GET" && req.Path == "/api/getconfig":
		return a.getConfig(r)
	case req.Method == "POST" && req.Path == "/api/new":
		return a.addLinks(r)
	case req.Method == "DELETE" && len(req.Path) > len("/api/del/") && strings.HasPrefix(req.Path, "/api/del/"):
		return a.deleteLink(r)
	case req.Method == "POST" && req.Path == "/api/login":
		return a.login(r)
	case req.Method == "DELETE" && req.Path == "/api/logout":
		return a.logout(r)
	case req.Method == "POST" && req.Path == "/api/expand":
		return a.expand(r)
	case req.Method == "GET" && req.Path == "/api/whoami":
		return a.whoami(r)
	}

	// The frontend routes.
	if !a.conf.DisableFrontend {
		// Redirect /admin/manage to /admin/manage/, served by the
		// frontend, when a custom landing directory is configured.
		if a.hasLanding {
			if req.Path == "/admin/manage" {
				return plainResponse(307, "location", "/admin/manage/")
			}
			if strings.HasPrefix(req.Path, "/admin/manage/") {
				return a.serveFile(r, a.frontend, strings.TrimPrefix(req.Path, "/admin/manage/"))
			}
		}
		return a.serveFile(r, a.mountFor(req.Path), strings.TrimPrefix(req.Path, "/"))
	}

	// With the frontend disabled, every other request gets the 404 page.
	return a.error404(r)
}

// mountFor returns the files service that handles a path: the custom landing
// directory when one is configured, the frontend otherwise.
func (a *App) mountFor(path string) *filesService {
	if a.hasLanding {
		return a.landing
	}
	return a.frontend
}

// serveFile handles a request with a files service: non-GET/HEAD requests
// get the files 405, missing files fall back to the 404 page.
func (a *App) serveFile(r *request, files *filesService, tail string) *response {
	if r.http.Method != "GET" && r.http.Method != "HEAD" {
		return errorText(405, "Request did not meet this resource's requirements.")
	}
	if files == nil {
		return a.error404(r)
	}
	if resp := files.serve(r.http, tail); resp != nil {
		return &response{http: resp}
	}
	return a.error404(r)
}

// error404 serves the 404 page with a Not Found status.
func (a *App) error404(r *request) *response {
	const page = "./frontend/static/404.html"
	info, err := os.Stat(page)
	if err != nil {
		return plainText(404, "Not Found")
	}
	resp := namedFile(r.http, page, info)
	if resp == nil {
		return plainText(404, "Not Found")
	}
	resp.StatusCode = 404
	return &response{http: resp}
}

// countSegments counts the non-empty path segments of a normalized path.
func countSegments(path string) int {
	if path == "" || path == "/" {
		return 0
	}
	return strings.Count(strings.TrimPrefix(path, "/"), "/") + 1
}

// normalizePath merges runs of slashes into single ones, the way the
// reference's NormalizePath(MergeOnly) middleware does.
func normalizePath(path string) string {
	if !strings.Contains(path, "//") {
		return path
	}
	var b strings.Builder
	b.Grow(len(path))
	last := byte(0)
	for i := 0; i < len(path); i++ {
		c := path[i]
		if c == '/' && last == '/' {
			continue
		}
		b.WriteByte(c)
		last = c
	}
	return b.String()
}

// HTTPHeader returns the response headers, creating them when missing.
func (r *response) HTTPHeader() *httpx.Header {
	if r.http.Header == nil {
		r.http.Header = &httpx.Header{}
	}
	return r.http.Header
}

// plainText builds a text/plain response without a charset, as the
// reference's Text response does.
func plainText(status int, body string) *response {
	return &response{http: httpx.Text(status, body)}
}

// errorText builds the text/plain; charset=utf-8 response the reference's
// error helpers produce.
func errorText(status int, body string) *response {
	return &response{http: httpx.ErrorText(status, body)}
}

// plainResponse builds a response with only a location header, used for the
// admin redirect.
func plainResponse(status int, name, value string) *response {
	h := &httpx.Header{}
	h.Add(name, value)
	return &response{http: &httpx.Response{StatusCode: status, Header: h, Body: httpx.EmptyBody()}}
}
