// Command mcp-llms-txt serves the llms-txt MCP server on stdio.
package main

import (
	"fmt"
	"os"

	llmstxt "github.com/basitalisandhu/dev-mcp-servers/packages/llms-txt"
)

func main() {
	if err := llmstxt.NewServer().Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "[%s] fatal: %v\n", llmstxt.ServerName, err)
		os.Exit(1)
	}
}
