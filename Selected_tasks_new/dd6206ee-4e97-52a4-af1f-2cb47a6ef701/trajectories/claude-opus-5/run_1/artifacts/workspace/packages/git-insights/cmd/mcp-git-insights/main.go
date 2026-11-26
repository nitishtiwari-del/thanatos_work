// Command mcp-git-insights serves the git-insights MCP server on stdio.
package main

import (
	"fmt"
	"os"

	gitinsights "github.com/basitalisandhu/dev-mcp-servers/packages/git-insights"
)

func main() {
	if err := gitinsights.NewServer().Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", gitinsights.ServerName, err)
		os.Exit(1)
	}
}
