// Command mcp-jwt-tools serves the jwt-tools MCP server on stdio.
package main

import (
	"fmt"
	"os"

	jwttools "github.com/basitalisandhu/dev-mcp-servers/packages/jwt-tools"
)

func main() {
	if err := jwttools.NewServer().Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", jwttools.ServerName, err)
		os.Exit(1)
	}
}
