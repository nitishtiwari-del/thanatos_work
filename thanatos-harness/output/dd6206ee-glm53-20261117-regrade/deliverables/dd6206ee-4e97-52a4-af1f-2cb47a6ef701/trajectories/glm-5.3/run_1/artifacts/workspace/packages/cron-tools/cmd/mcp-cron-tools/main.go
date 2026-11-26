// Command mcp-cron-tools serves the cron-tools MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/cron-tools"
)

func main() {
	if err := crontools.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", crontools.ServerName, err)
		os.Exit(1)
	}
}
