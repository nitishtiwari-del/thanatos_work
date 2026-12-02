// Command realworld is the request driver for the Gin-flavoured service.
//
// It reads a sequence of request lines, each "METHOD PATH" optionally followed
// by a body argument, runs them through the in-process router against a single
// backing store, and prints the observed status, route tag and JSON body for
// the final request, plus the recorded store effect. Driving the service in
// process keeps the measurement offline while still exercising the framework
// routing, binding, error and persistence contract.
//
// Exit contract:
//
//	0  success
//	2  usage error (unknown flag, unknown subcommand, bad --seed)
//	3  malformed driver request line; stderr names the one-based line number
//	4  input path could not be read
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"realworld/internal/ginapi"
	"realworld/internal/store"
)

type options struct {
	seeds   []string
	command string
	paths   []string
}

func parseArgs(argv []string) (options, bool) {
	opts := options{}
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--seed":
			i++
			if i >= len(argv) {
				return opts, false
			}
			opts.seeds = append(opts.seeds, argv[i])
		case strings.HasPrefix(token, "-"):
			return opts, false
		case opts.command == "":
			opts.command = token
		default:
			opts.paths = append(opts.paths, token)
		}
	}
	if opts.command != "request" && opts.command != "effect" {
		return opts, false
	}
	return opts, true
}

// requestLine is one parsed "METHOD PATH [BODY]" record.
type requestLine struct {
	method string
	path   string
	body   string
}

func parseLine(raw string) (requestLine, bool) {
	fields := strings.SplitN(strings.TrimRight(raw, "\n"), " ", 3)
	if len(fields) < 2 {
		return requestLine{}, false
	}
	if fields[0] == "" || !strings.HasPrefix(fields[1], "/") {
		return requestLine{}, false
	}
	body := ""
	if len(fields) == 3 {
		body = fields[2]
	}
	return requestLine{method: fields[0], path: fields[1], body: body}, true
}

func readPayload(paths []string) (string, bool) {
	if len(paths) == 0 {
		blob, _ := io.ReadAll(bufio.NewReader(os.Stdin))
		return string(blob), true
	}
	var chunks strings.Builder
	for _, path := range paths {
		blob, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "realworld: cannot read %s\n", path)
			return "", false
		}
		chunks.Write(blob)
	}
	return chunks.String(), true
}

func run() int {
	opts, ok := parseArgs(os.Args[1:])
	if !ok {
		return 2
	}

	payload, readable := readPayload(opts.paths)
	if !readable {
		return 4
	}

	st := store.New()
	api := ginapi.New(st)

	// Seeds prime the store with existing rows. Each seed is "slug|title|body".
	for _, seed := range opts.seeds {
		parts := strings.SplitN(seed, "|", 3)
		if len(parts) != 3 {
			fmt.Fprintf(os.Stderr, "realworld: malformed seed %q\n", seed)
			return 2
		}
		st.SaveArticle(store.Article{Slug: parts[0], Title: parts[1], Body: parts[2]})
	}

	var last ginapi.Response
	handled := false
	lineNo := 0
	for _, raw := range strings.Split(payload, "\n") {
		if strings.TrimSpace(raw) == "" {
			lineNo++
			continue
		}
		lineNo++
		req, good := parseLine(raw)
		if !good {
			fmt.Fprintf(os.Stderr, "realworld: malformed request at line %d\n", lineNo)
			return 3
		}
		last = api.Handle(req.method, req.path, req.body)
		handled = true
	}

	if !handled {
		// Empty input: no request ran. Report the empty store effect.
		if opts.command == "effect" {
			fmt.Printf("rows=%d deletes=%d\n", st.Rows(), st.DeleteCount)
			return 0
		}
		fmt.Printf("status=0 route=none body=\n")
		return 0
	}

	if opts.command == "effect" {
		fmt.Printf("rows=%d deletes=%d\n", last.Rows, last.Deletes)
		return 0
	}
	fmt.Printf("status=%d route=%s body=%s\n", last.Status, last.Route, last.Body)
	return 0
}

func main() {
	os.Exit(run())
}
