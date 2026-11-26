// Command markdown2 converts Markdown text to HTML.
package main

import (
	"os"

	"github.com/trentm/python-markdown2/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
