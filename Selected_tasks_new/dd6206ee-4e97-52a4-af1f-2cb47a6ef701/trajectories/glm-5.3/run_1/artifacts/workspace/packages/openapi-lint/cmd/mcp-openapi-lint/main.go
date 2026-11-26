// Command mcp-openapi-lint serves the openapi-lint MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/openapi-lint"
)

func main() {
	if err := openapilint.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", openapilint.ServerName, err)
		os.Exit(1)
	}
}
