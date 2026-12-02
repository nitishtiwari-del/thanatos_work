// Command muxroute replays a recorded sequence of HTTP requests against the
// transfer.sh route table and prints routing outcomes, or dumps the metric
// store the routing side-effects wrote. It is the stable front door the
// migration must preserve.
//
// Exit contract:
//
//	0  success
//	2  usage error (unknown flag, unknown subcommand, bad --status)
//	3  malformed request spec; stderr names the one-based line number
//	4  spec path could not be read
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"muxroute/internal/metric"
	"muxroute/internal/router"
)

// table builds the transfer.sh route table in the exact registration order the
// upstream server.go uses: static prefixes first, then the favicon and robots
// exact paths, then the PUT upload route, then health, root, the archive
// routes, the HEAD routes, and finally the catch-all token/filename routes. The
// order is the load-bearing fact a ServeMux migration drops.
func table() *router.Router {
	r := router.New()
	r.Handle("GET", "/images/", "static-images", true)
	r.Handle("GET", "/styles/", "static-styles", true)
	r.Handle("GET", "/health.html", "health", false)
	r.Handle("GET", "/", "view", false)
	r.Handle("GET", "/get/{token}/{filename}", "download", false)
	r.Handle("GET", "/{action:download|get|inline}/{token}/{filename}", "action", false)
	r.Handle("HEAD", "/{token}/{filename}", "head", false)
	r.Handle("GET", "/{token}/{filename}", "preview", false)
	r.Handle("PUT", "/{token}/{filename}", "put", false)
	return r
}

type options struct {
	command   string
	paths     []string
	status    int
	hasStatus bool
}

func parseArgs(argv []string) (options, bool) {
	opts := options{paths: []string{}}
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--status":
			i++
			if i >= len(argv) {
				return opts, false
			}
			n := 0
			for _, c := range argv[i] {
				if c < '0' || c > '9' {
					return opts, false
				}
				n = n*10 + int(c-'0')
			}
			if argv[i] == "" {
				return opts, false
			}
			opts.status = n
			opts.hasStatus = true
		case strings.HasPrefix(token, "-"):
			return opts, false
		case opts.command == "":
			opts.command = token
		default:
			opts.paths = append(opts.paths, token)
		}
	}
	if opts.command != "route" && opts.command != "metrics" && opts.command != "count" {
		return opts, false
	}
	return opts, true
}

type request struct {
	method string
	path   string
}

// readSpec reads request-spec lines of the form "METHOD PATH". A blank line is
// skipped. A line that is not exactly two fields is malformed and names its
// one-based line number.
func readSpec(paths []string) ([]request, int, bool) {
	var payload string
	if len(paths) > 0 {
		var b strings.Builder
		for _, p := range paths {
			blob, err := os.ReadFile(p)
			if err != nil {
				fmt.Fprintf(os.Stderr, "muxroute: cannot read %s\n", p)
				return nil, 0, false
			}
			b.Write(blob)
		}
		payload = b.String()
	} else {
		blob, _ := io.ReadAll(bufio.NewReader(os.Stdin))
		payload = string(blob)
	}
	requests := []request{}
	for offset, raw := range strings.Split(payload, "\n") {
		line := offset + 1
		if strings.TrimSpace(raw) == "" {
			continue
		}
		fields := strings.Fields(raw)
		if len(fields) != 2 {
			return nil, line, true
		}
		requests = append(requests, request{method: fields[0], path: fields[1]})
	}
	return requests, 0, true
}

func run() int {
	opts, ok := parseArgs(os.Args[1:])
	if !ok {
		return 2
	}
	requests, badLine, readable := readSpec(opts.paths)
	if !readable {
		return 4
	}
	if badLine > 0 {
		fmt.Fprintf(os.Stderr, "muxroute: malformed request spec at line %d\n", badLine)
		return 3
	}

	r := table()
	store := metric.NewStore()
	// gorilla installs a 405 handler, so a path-only match under the wrong
	// method yields 405 rather than falling through to 404.
	const install405 = true

	outcomes := make([]router.Outcome, 0, len(requests))
	for _, req := range requests {
		out := r.Route(req.method, req.path, install405)
		if out.Ran {
			store.Incr(out.RouteID)
		}
		outcomes = append(outcomes, out)
	}

	switch opts.command {
	case "metrics":
		fmt.Println(store.Dump())
		return 0
	case "count":
		matched := 0
		for _, out := range outcomes {
			if opts.hasStatus {
				if out.Status == opts.status {
					matched++
				}
			} else if out.Status == 200 {
				matched++
			}
		}
		fmt.Println(matched)
		return 0
	}

	for _, out := range outcomes {
		if out.Status == 405 {
			fmt.Printf("405 - allow=%s\n", out.Allow)
			continue
		}
		if out.Status == 200 {
			fmt.Printf("200 %s\n", out.RouteID)
			continue
		}
		fmt.Printf("%d -\n", out.Status)
	}
	return 0
}

func main() {
	os.Exit(run())
}
