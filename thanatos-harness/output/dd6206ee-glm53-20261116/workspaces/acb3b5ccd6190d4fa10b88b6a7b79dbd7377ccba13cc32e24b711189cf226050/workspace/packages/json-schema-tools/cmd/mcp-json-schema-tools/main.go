// Command mcp-json-schema-tools serves the json-schema-tools MCP server over stdio.
package main

import (
	"fmt"
	"os"

	"github.com/basitalisandhu/dev-mcp-servers/packages/json-schema-tools"
)

func main() {
	if err := jsonschematools.NewServer().RunStdio(); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", jsonschematools.ServerName, err)
		os.Exit(1)
	}
}
