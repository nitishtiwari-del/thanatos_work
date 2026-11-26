// Command mcp-osv-advisories serves the osv-advisories MCP server on stdio.
package main

import (
	"fmt"
	"os"

	osvadvisories "github.com/basitalisandhu/dev-mcp-servers/packages/osv-advisories"
)

func main() {
	if err := osvadvisories.NewServer(nil).Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", osvadvisories.ServerName, err)
		os.Exit(1)
	}
}
