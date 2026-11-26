// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Command chhoto-url serves the short links of the Chhoto URL server: the JSON
// and text API, the short link redirects and the web frontend.
package main

import (
	"log"
	"strconv"
	"strings"

	"chhoto-url/internal/config"
	"chhoto-url/internal/database"
	"chhoto-url/internal/hits"
	"chhoto-url/internal/httpx"
	"chhoto-url/internal/router"
	"chhoto-url/internal/services"
	"chhoto-url/internal/session"
)

func main() {
	conf := config.Read()

	db, err := database.Open(conf.DBLocation)
	if err != nil {
		log.Fatalf("Could not open the database: %v", err)
	}
	defer db.Close()
	db.Init(conf.UseWALMode, conf.EnsureAcid)

	cleaner := hits.NewCleaner(db, conf.UseWALMode)
	defer cleaner.Close()

	queue := hits.New(db)
	defer queue.Close()

	store, err := session.New()
	if err != nil {
		log.Fatalf("Could not create the session store: %v", err)
	}

	svc := services.New(conf, db, queue, store)
	server := httpx.New(pipeline(conf, store, svc.Routes()))
	listenAddress := conf.ListenAddress + ":" + strconv.Itoa(int(conf.Port))
	if err := server.Listen(listenAddress); err != nil {
		log.Fatalf("Could not bind the address: %v", err)
	}
	if err := server.Serve(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

// pipeline composes the middlewares around the router, in the order the
// original wraps them: the default headers outermost, then the session, then
// the path normaliser, then the compressor, then the router.
func pipeline(conf *config.Config, store *session.Store, rt *router.Router) httpx.Handler {
	return func(req *httpx.Request) *httpx.Response {
		sess, finish := store.Middleware()(req)
		req.Session = sess

		normalizePath(req)

		resp := httpx.ApplyCompression(req, rt.Serve(req))

		// The session middleware writes its cookie on the way out, and the
		// default headers land after everything else the application produced.
		resp = finish(resp)
		if conf.CacheControlHeader != nil && !resp.HasHeader("cache-control") {
			resp.SetHeader("cache-control", *conf.CacheControlHeader)
		}
		return resp
	}
}

// normalizePath merges repeated slashes of the request path into single ones,
// which is what the router of the original matches and its normaliser does for
// trailing ones; the query is not touched.
func normalizePath(req *httpx.Request) {
	if !strings.Contains(req.Path, "//") {
		return
	}
	var sb strings.Builder
	sb.Grow(len(req.Path))
	for i := 0; i < len(req.Path); i++ {
		if req.Path[i] == '/' && i > 0 && req.Path[i-1] == '/' {
			continue
		}
		sb.WriteByte(req.Path[i])
	}
	req.Path = sb.String()
}
