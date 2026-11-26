// Command mcp-osv-advisories serves the osv-advisories MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/osv-advisories"
)

func main() {
	if err := osvadvisories.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", osvadvisories.ServerName, err)
		os.Exit(1)
	}
}
