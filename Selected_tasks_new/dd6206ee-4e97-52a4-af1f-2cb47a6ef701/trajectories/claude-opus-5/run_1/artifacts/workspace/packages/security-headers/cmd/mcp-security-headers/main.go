// Command mcp-security-headers serves the security-headers MCP server on stdio.
package main

import (
	"fmt"
	"os"

	securityheaders "github.com/basitalisandhu/dev-mcp-servers/packages/security-headers"
)

func main() {
	server := securityheaders.NewServer(securityheaders.Options{})
	if err := server.Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", securityheaders.ServerName, err)
		os.Exit(1)
	}
}
