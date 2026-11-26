// Command mcp-git-insights serves the git-insights MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/git-insights"
)

func main() {
	if err := gitinsights.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", gitinsights.ServerName, err)
		os.Exit(1)
	}
}
