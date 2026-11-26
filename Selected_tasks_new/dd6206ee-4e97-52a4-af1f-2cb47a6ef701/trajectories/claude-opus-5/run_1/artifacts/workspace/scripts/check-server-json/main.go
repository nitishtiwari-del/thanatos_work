// Command check-server-json validates every packages/<name>/server.json against the
// vendored MCP registry schema (scripts/server.schema.json, from
// https://static.modelcontextprotocol.io/schemas/2025-12-11/server.schema.json) and checks
// that it agrees with the repository layout. It runs offline.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsonschema"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

func main() {
	os.Exit(run())
}

func run() int {
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	schemaText, err := nodefs.ReadFile(filepath.Join(root, "scripts", "server.schema.json"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	schemaValue, err := jsval.Parse(string(schemaText))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	schema, err := jsonschema.Compile(schemaValue, jsonschema.Draft07)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	entries, err := nodefs.ReadDir(filepath.Join(root, "packages"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	failures := 0
	for _, name := range names {
		dir := filepath.Join(root, "packages", name)
		text, readErr := nodefs.ReadFile(filepath.Join(dir, "server.json"))
		if readErr != nil {
			fmt.Fprintf(os.Stderr, "%s: %s\n", name, readErr)
			failures++
			continue
		}
		server, parseErr := jsval.Parse(string(text))
		if parseErr != nil {
			fmt.Fprintf(os.Stderr, "%s: %s\n", name, parseErr)
			failures++
			continue
		}
		if packages := server.Get("packages"); !packages.IsUndefined() && !packages.IsNull() && !packages.IsArray() {
			// The reference reads server.packages as an array; anything else stops it here.
			fmt.Fprintf(os.Stderr, "%s: packages is not an array\n", name)
			return 1
		}
		problems := []string{}
		for _, e := range schema.Validate(server) {
			path := e.InstancePath
			if path == "" {
				path = "/"
			}
			problems = append(problems, fmt.Sprintf("%s %s", path, e.Message))
		}
		wantName := "io.github.basitalisandhu/" + name
		if !server.Get("name").IsString() || server.Get("name").Str() != wantName {
			problems = append(problems, "name should be "+wantName)
		}
		oci := jsval.Undef()
		for _, pkg := range server.Get("packages").Items() {
			if pkg.Get("registryType").IsString() && pkg.Get("registryType").Str() == "oci" {
				oci = pkg
				break
			}
		}
		if oci.IsUndefined() {
			problems = append(problems, "no oci package entry")
		} else {
			want := fmt.Sprintf("ghcr.io/basitalisandhu/mcp-%s:%s", name, stringOf(server.Get("version")))
			if identifier := oci.Get("identifier"); !identifier.IsString() || identifier.Str() != want {
				problems = append(problems, fmt.Sprintf("oci identifier %s should be %s", stringOf(identifier), want))
			}
			if transport := oci.Get("transport"); !transport.Get("type").IsString() || transport.Get("type").Str() != "stdio" {
				problems = append(problems, "transport must be stdio")
			}
		}
		if subfolder := server.Get("repository").Get("subfolder"); !subfolder.IsString() || subfolder.Str() != "packages/"+name {
			problems = append(problems, "repository.subfolder should be packages/"+name)
		}
		cmd := filepath.Join(dir, "cmd", "mcp-"+name)
		if !holdsGoFile(cmd) {
			problems = append(problems, fmt.Sprintf("packages/%s/cmd/mcp-%s must hold the server's main package", name, name))
		}
		if len(problems) > 0 {
			failures++
			fmt.Fprintf(os.Stderr, "%s:\n  %s\n", name, strings.Join(problems, "\n  "))
			continue
		}
		fmt.Printf("%s: ok (%d/100 chars)\n", name, len(utf16.Encode([]rune(server.Get("description").Str()))))
	}
	if failures > 0 {
		fmt.Fprintf(os.Stderr, "%d server.json file(s) failed\n", failures)
		return 1
	}
	return 0
}

// holdsGoFile reports whether the directory exists and holds at least one Go file.
func holdsGoFile(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".go") {
			return true
		}
	}
	return false
}

// stringOf renders a value the way a template literal would.
func stringOf(v jsval.Value) string {
	switch v.Kind() {
	case jsval.String:
		return v.Str()
	case jsval.Number:
		return jsval.NumberString(v.Num())
	case jsval.Bool:
		if v.Bool() {
			return "true"
		}
		return "false"
	case jsval.Null:
		return "null"
	case jsval.Undefined:
		return "undefined"
	case jsval.Array:
		parts := make([]string, 0, len(v.Items()))
		for _, item := range v.Items() {
			if item.IsNull() || item.IsUndefined() {
				parts = append(parts, "")
				continue
			}
			parts = append(parts, stringOf(item))
		}
		return strings.Join(parts, ",")
	default:
		return "[object Object]"
	}
}
