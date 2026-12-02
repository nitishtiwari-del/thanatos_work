// Command line front door for routekit.
//
// Invocation:
//   routekit [--table FILE] <match|routes|bucket|priority|width|params> [ARGS...]
//
// Exit contract:
//   0  success
//   2  usage error (unknown flag, unknown subcommand, missing operand)
//   3  malformed route table; stderr names the one-based pattern index
//   4  table path could not be read
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"routekit/internal/router"
)

type options struct {
	table   string
	command string
	rest    []string
}

func parseArgs(argv []string) (options, bool) {
	opts := options{rest: []string{}}
	i := 0
	for i < len(argv) {
		token := argv[i]
		switch {
		case token == "--table":
			i++
			if i >= len(argv) {
				return opts, false
			}
			opts.table = argv[i]
		case strings.HasPrefix(token, "--"):
			return opts, false
		case opts.command == "":
			opts.command = token
		default:
			opts.rest = append(opts.rest, token)
		}
		i++
	}
	known := map[string]bool{
		"match": true, "routes": true, "bucket": true,
		"priority": true, "width": true, "params": true,
	}
	if !known[opts.command] {
		return opts, false
	}
	return opts, true
}

// readPatterns reads one pattern per non-empty line from the table file, or from
// stdin when no --table was given.
func readPatterns(opts options) ([]string, bool) {
	var payload string
	if opts.table != "" {
		blob, err := os.ReadFile(opts.table)
		if err != nil {
			fmt.Fprintf(os.Stderr, "routekit: cannot read %s\n", opts.table)
			return nil, false
		}
		payload = string(blob)
	} else {
		blob, _ := io.ReadAll(bufio.NewReader(os.Stdin))
		payload = string(blob)
	}
	patterns := []string{}
	for _, raw := range strings.Split(payload, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns, true
}

// buildTree registers every pattern, returning the one-based index of the first
// pattern that conflicts or is invalid, or 0 when the whole table is well formed.
func buildTree(patterns []string) (*router.Tree, int) {
	tree := router.NewTree()
	for idx, pattern := range patterns {
		if !tree.Add(pattern) {
			return nil, idx + 1
		}
	}
	return tree, 0
}

// marshalMatch writes the match result with params in capture order. Params is
// always a (possibly empty) array, never null.
func marshalMatch(m router.Match) string {
	var buf bytes.Buffer
	buf.WriteString("{\"pattern\":")
	key, _ := json.Marshal(m.Pattern)
	buf.Write(key)
	buf.WriteString(",\"params\":[")
	for i, p := range m.Params {
		if i > 0 {
			buf.WriteByte(',')
		}
		k, _ := json.Marshal(p.Key)
		v, _ := json.Marshal(p.Value)
		buf.WriteString("{\"key\":")
		buf.Write(k)
		buf.WriteString(",\"value\":")
		buf.Write(v)
		buf.WriteByte('}')
	}
	buf.WriteString("],\"redirect\":")
	if m.Redirect {
		buf.WriteString("true")
	} else {
		buf.WriteString("false")
	}
	buf.WriteByte('}')
	return buf.String()
}

func run() int {
	opts, ok := parseArgs(os.Args[1:])
	if !ok {
		return 2
	}

	switch opts.command {
	case "bucket":
		if len(opts.rest) < 1 {
			return 2
		}
		seed, err := strconv.Atoi(opts.rest[0])
		if err != nil {
			return 2
		}
		fmt.Printf("%d\n", router.Bucket(seed))
		return 0
	case "priority":
		if len(opts.rest) < 3 {
			return 2
		}
		weight, e1 := strconv.Atoi(opts.rest[0])
		span, e2 := strconv.Atoi(opts.rest[1])
		total, e3 := strconv.Atoi(opts.rest[2])
		if e1 != nil || e2 != nil || e3 != nil {
			return 2
		}
		fmt.Printf("%d\n", router.Priority(weight, span, total))
		return 0
	case "width":
		if len(opts.rest) < 1 {
			return 2
		}
		fmt.Printf("%d\n", router.Width(opts.rest[0]))
		return 0
	case "params":
		if len(opts.rest) < 1 {
			return 2
		}
		fmt.Printf("%d\n", router.CountParams(opts.rest[0]))
		return 0
	}

	// match and routes both need the route table.
	patterns, readable := readPatterns(opts)
	if !readable {
		return 4
	}
	tree, bad := buildTree(patterns)
	if bad != 0 {
		fmt.Fprintf(os.Stderr, "routekit: malformed route table at pattern %d\n", bad)
		return 3
	}

	if opts.command == "routes" {
		blob, _ := json.Marshal(tree.Order)
		fmt.Printf("%s\n", blob)
		return 0
	}

	// match: the first rest arg is the request path.
	if len(opts.rest) < 1 {
		return 2
	}
	match, found := tree.Lookup(opts.rest[0])
	if !found {
		fmt.Println("null")
		return 0
	}
	fmt.Printf("%s\n", marshalMatch(match))
	return 0
}

func main() {
	os.Exit(run())
}
