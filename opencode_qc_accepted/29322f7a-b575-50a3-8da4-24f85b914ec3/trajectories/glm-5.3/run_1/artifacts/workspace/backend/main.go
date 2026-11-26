// SPDX-FileCopyrightText: 2023-2026 Sayantan Santra <sayantan.santra689@gmail.com>
// SPDX-License-Identifier: MIT

// Command chhoto-url is a self-hosted URL shortener: a JSON API, short-link
// redirects and a web frontend, backed by SQLite.
package main

import (
	"fmt"
	"os"

	"chhoto-url/internal/app"
	"chhoto-url/internal/config"
	"chhoto-url/internal/httpx"
)

func main() {
	fmt.Fprintln(os.Stderr, "----------------------------------------------------------------------")
	fmt.Fprintf(os.Stderr, "INFO Starting Chhoto URL Server v%s\n", config.Version)
	fmt.Fprintln(os.Stderr, "INFO Source: https://github.com/SinTan1729/chhoto-url")
	fmt.Fprintln(os.Stderr, "----------------------------------------------------------------------")

	conf := config.Read()

	application, err := app.New(conf)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR unable to open the database: %v\n", err)
		os.Exit(1)
	}
	defer application.Close()

	// The background workers: hit updates and the hourly cleanup.
	stopHits := make(chan struct{})
	go application.RunHitsWorker(stopHits)
	defer close(stopHits)
	stopCleaner := make(chan struct{})
	go application.RunCleaner(conf.DBLocation, stopCleaner)
	defer close(stopCleaner)

	server := &httpx.Server{
		Addr:    fmt.Sprintf("%s:%d", conf.ListenAddress, conf.Port),
		Handler: application.Handle,
	}
	if err := server.Listen(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR unable to start the server: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "INFO Server has started listening to %s on port %d.\n", conf.ListenAddress, conf.Port)
	if err := server.Serve(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR %v\n", err)
		os.Exit(1)
	}
}
