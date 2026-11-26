// Command mcp-regex-lab serves the regex-lab MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/regex-lab"
)

func main() {
	if err := regexlab.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", regexlab.ServerName, err)
		os.Exit(1)
	}
}
