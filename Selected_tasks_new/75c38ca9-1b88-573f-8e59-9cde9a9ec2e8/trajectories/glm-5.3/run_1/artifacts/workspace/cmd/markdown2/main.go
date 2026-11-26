// Command markdown2 converts Markdown text to HTML, mirroring the original
// `markdown2` command line tool.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/trentm/python-markdown2"
)

// parsePyInt mirrors Python's int(earg) attempt in the original's main: it
// succeeds only for plain decimal literals.
func parsePyInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	rs := []rune(s)
	if rs[0] == '+' || rs[0] == '-' {
		rs = rs[1:]
	}
	if len(rs) == 0 {
		return 0, false
	}
	n := 0
	for _, r := range rs {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	if s[0] == '-' {
		n = -n
	}
	return n, true
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(argv []string) int {
	opts, err := parseArgs(argv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "usage: markdown2 [PATHS...]")
		fmt.Fprintln(os.Stderr, "markdown2: error: "+err.Error())
		return 2
	}
	if opts.help {
		fmt.Print(helpText)
		return 0
	}
	if opts.version {
		fmt.Printf("markdown2 %s\n", markdown2.Version)
		return 0
	}

	var extras map[string]any
	if len(opts.extras) > 0 {
		extras = map[string]any{}
		for _, s := range opts.extras {
			for _, e := range strings.FieldsFunc(s, func(r rune) bool {
				return r == ',' || r == ';' || r == ':' || r == ' '
			}) {
				if idx := strings.Index(e, "="); idx >= 0 {
					ename, earg := e[:idx], e[idx+1:]
					if n, ok := parsePyInt(earg); ok {
						extras[ename] = n
					} else {
						extras[ename] = earg
					}
				} else {
					extras[e] = nil
				}
			}
		}
	}

	var linkPatterns []markdown2.LinkPattern
	if opts.linkPatternsFile != "" {
		data, err := os.ReadFile(opts.linkPatternsFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		linkPatterns, err = markdown2.ParseLinkPatternsFile(opts.linkPatternsFile, string(data))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}

	paths := opts.paths
	if len(paths) == 0 {
		paths = []string{"-"}
	}
	for _, path := range paths {
		var text string
		if path == "-" {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			text = decodeStdin(b)
		} else {
			b, err := os.ReadFile(path)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			text, err = decodeFile(b, opts.encoding)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		}
		result, err := markdown2.Markdown(text, markdown2.Options{
			HTML4Tags:    opts.html4tags,
			SafeMode:     opts.safeMode,
			Extras:       extras,
			LinkPatterns: linkPatterns,
			UseFileVars:  opts.useFileVars,
			CLI:          true,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if opts.output != "" {
			if err := os.WriteFile(opts.output, []byte(result.HTML), 0644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		} else {
			if _, err := os.Stdout.Write(encodeStdinText(result.HTML)); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		}
	}
	return 0
}
