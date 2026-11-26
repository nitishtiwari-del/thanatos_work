// Command mcp-security-headers serves the security-headers MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/security-headers"
)

func main() {
	if err := securityheaders.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", securityheaders.ServerName, err)
		os.Exit(1)
	}
}
