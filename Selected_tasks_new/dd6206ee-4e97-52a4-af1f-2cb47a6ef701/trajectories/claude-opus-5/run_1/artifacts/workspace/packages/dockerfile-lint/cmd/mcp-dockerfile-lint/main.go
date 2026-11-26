// Command mcp-dockerfile-lint serves the dockerfile-lint MCP server on stdio.
package main

import (
	"fmt"
	"os"

	dockerfilelint "github.com/basitalisandhu/dev-mcp-servers/packages/dockerfile-lint"
)

func main() {
	if err := dockerfilelint.NewServer().Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", dockerfilelint.ServerName, err)
		os.Exit(1)
	}
}
