// Command cmdtree dispatches a small command tree.
//
// Usage: cmdtree [--budget N] [--step N] <list|tree|plan|resolve> [PATH...]
//
// Exit contract:
//
//	0  success
//	2  usage error (unknown flag, bad --budget or --step integer, no command)
//	3  unknown command name on the resolve path
//	4  plan file could not be read
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"cmdtree/internal/command"
)

const usage = "cmdtree: usage: cmdtree [--budget N] [--step N] <list|tree|plan|resolve> [PATH...]"

type options struct {
	budget  int
	step    int
	command string
	paths   []string
}

// build registers the fixed command tree in first-seen order. The ordering is
// the observable the migration must preserve.
func build() *command.Command {
	root := command.New("cmdtree")
	srv := root.Add("serve")
	srv.Add("start")
	srv.Add("stop")
	root.Add("auth")
	db := root.Add("db")
	db.Add("migrate")
	db.Add("seed")
	root.Add("version")
	return root
}

func parseArgs(argv []string) (options, bool) {
	opts := options{budget: 0, step: 1, paths: []string{}}
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--budget":
			i++
			if i >= len(argv) {
				return opts, false
			}
			n, err := strconv.Atoi(argv[i])
			if err != nil {
				return opts, false
			}
			opts.budget = n
		case token == "--step":
			i++
			if i >= len(argv) {
				return opts, false
			}
			n, err := strconv.Atoi(argv[i])
			if err != nil {
				return opts, false
			}
			opts.step = n
		case strings.HasPrefix(token, "-"):
			return opts, false
		case opts.command == "":
			opts.command = token
		default:
			opts.paths = append(opts.paths, token)
		}
	}
	if opts.command != "list" && opts.command != "tree" && opts.command != "plan" && opts.command != "resolve" {
		return opts, false
	}
	return opts, true
}

// marshalList writes the root's children in first-seen order. Handing the map
// to encoding/json would sort the keys and lose the source's order.
func marshalList(root *command.Command) string {
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, name := range root.Order() {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(name)
		buf.Write(key)
	}
	buf.WriteByte(']')
	return buf.String()
}

func run() int {
	opts, ok := parseArgs(os.Args[1:])
	if !ok {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}

	root := build()

	switch opts.command {
	case "list":
		fmt.Println(marshalList(root))
		return 0
	case "tree":
		blob, _ := json.Marshal(command.TreeByDepth(root))
		fmt.Printf("%s\n", blob)
		return 0
	case "resolve":
		node, unknown := root.Resolve(opts.paths)
		if unknown != "" {
			fmt.Fprintf(os.Stderr, "cmdtree: unknown command %q\n", unknown)
			return 3
		}
		fmt.Printf("%s depth=%d\n", node.Name, node.Depth)
		return 0
	case "plan":
		if len(opts.paths) > 0 {
			if _, err := os.ReadFile(opts.paths[0]); err != nil {
				fmt.Fprintf(os.Stderr, "cmdtree: cannot read %s\n", opts.paths[0])
				return 4
			}
		}
		q, r := command.DivMod(opts.budget, opts.step)
		count := len(root.Order())
		weight := command.Weight(opts.budget, count)
		fmt.Printf("q=%d r=%d weight=%s\n", q, r, weight)
		return 0
	}
	return 2
}

func main() {
	os.Exit(run())
}
