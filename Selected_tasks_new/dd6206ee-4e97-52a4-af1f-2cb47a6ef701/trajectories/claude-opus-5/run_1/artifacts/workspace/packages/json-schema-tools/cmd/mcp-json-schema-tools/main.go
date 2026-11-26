// Command mcp-json-schema-tools serves the json-schema-tools MCP server on stdio.
package main

import (
	"fmt"
	"os"

	jsonschematools "github.com/basitalisandhu/dev-mcp-servers/packages/json-schema-tools"
)

func main() {
	if err := jsonschematools.NewServer().Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", jsonschematools.ServerName, err)
		os.Exit(1)
	}
}
