// Command mcp-dockerfile-lint serves the dockerfile-lint MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/dockerfile-lint"
)

func main() {
	if err := dockerfilelint.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", dockerfilelint.ServerName, err)
		os.Exit(1)
	}
}
