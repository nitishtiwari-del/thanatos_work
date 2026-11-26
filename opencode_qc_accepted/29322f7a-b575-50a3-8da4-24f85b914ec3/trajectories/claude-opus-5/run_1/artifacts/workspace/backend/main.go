// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Command chhoto-url is a simple selfhosted URL shortener.
package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"github.com/SinTan1729/chhoto-url/backend/internal/config"
	"github.com/SinTan1729/chhoto-url/backend/internal/database"
	"github.com/SinTan1729/chhoto-url/backend/internal/handler"
	"github.com/SinTan1729/chhoto-url/backend/internal/httpd"
)

// hitsQueueSize is the number of pending hit updates kept in memory.
const hitsQueueSize = 1024

func main() {
	log.SetFlags(0)
	log.SetPrefix("")
	log.SetOutput(os.Stderr)

	fmt.Fprintln(os.Stderr, "----------------------------------------------------------------------")
	log.Printf("INFO  Starting Chhoto URL Server v%s", config.Version)
	log.Printf("INFO  Source: https://github.com/SinTan1729/chhoto-url")
	fmt.Fprintln(os.Stderr, "----------------------------------------------------------------------")

	cfg := config.Read()

	db, err := database.Open(cfg.DBLocation)
	if err != nil {
		fatal("Unable to open writer database: %v", err)
	}
	if err := db.Init(cfg.UseWALMode, cfg.EnsureACID); err != nil {
		fatal("%v", err)
	}
	if err := db.OpenReader(); err != nil {
		fatal("Unable to open reader database: %v", err)
	}

	hits := make(chan database.HitUpdate, hitsQueueSize)
	database.StartCleaner(db, cfg.UseWALMode)
	database.StartHitsWorker(db, hits)

	app := handler.New(&cfg, db, hits)
	address := net.JoinHostPort(cfg.ListenAddress, fmt.Sprint(cfg.Port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		fatal("Unable to bind to %s: %v", address, err)
	}
	log.Printf("INFO  Server has started listening to %s on port %d.",
		cfg.ListenAddress, cfg.Port)

	server := &httpd.Server{Handler: app.Handle}
	if err := server.Serve(listener); err != nil {
		fatal("Server error: %v", err)
	}
}

// fatal reports a startup failure and exits, so that a server which cannot run
// does not pretend to.
func fatal(format string, args ...any) {
	log.Printf("ERROR "+format, args...)
	os.Exit(1)
}
