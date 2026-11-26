// Command mcp-cron-tools serves the cron-tools MCP server on stdio.
package main

import (
	"fmt"
	"os"

	crontools "github.com/basitalisandhu/dev-mcp-servers/packages/cron-tools"
)

func main() {
	if err := crontools.NewServer().Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", crontools.ServerName, err)
		os.Exit(1)
	}
}
