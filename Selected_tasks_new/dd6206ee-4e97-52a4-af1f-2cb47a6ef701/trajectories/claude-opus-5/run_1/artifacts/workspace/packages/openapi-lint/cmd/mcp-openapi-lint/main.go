// Command mcp-openapi-lint serves the openapi-lint MCP server on stdio.
package main

import (
	"fmt"
	"os"

	openapilint "github.com/basitalisandhu/dev-mcp-servers/packages/openapi-lint"
)

func main() {
	if err := openapilint.NewServer().Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", openapilint.ServerName, err)
		os.Exit(1)
	}
}
