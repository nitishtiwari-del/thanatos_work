// Command mcp-regex-lab serves the regex-lab MCP server on stdio.
package main

import (
	"fmt"
	"os"

	regexlab "github.com/basitalisandhu/dev-mcp-servers/packages/regex-lab"
)

func main() {
	if err := regexlab.NewServer().Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", regexlab.ServerName, err)
		os.Exit(1)
	}
}
