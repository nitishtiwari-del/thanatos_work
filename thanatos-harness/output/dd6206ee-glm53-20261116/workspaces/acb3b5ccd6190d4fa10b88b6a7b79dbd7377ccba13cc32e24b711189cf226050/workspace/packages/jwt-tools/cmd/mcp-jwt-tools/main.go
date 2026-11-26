// Command mcp-jwt-tools serves the jwt-tools MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/jwt-tools"
)

func main() {
	if err := jwttools.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", jwttools.ServerName, err)
		os.Exit(1)
	}
}
