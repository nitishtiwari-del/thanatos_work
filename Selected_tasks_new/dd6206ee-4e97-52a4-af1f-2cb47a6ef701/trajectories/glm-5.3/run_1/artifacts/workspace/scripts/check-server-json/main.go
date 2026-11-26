// Command check-server-json validates every packages/<name>/server.json
// against scripts/server.schema.json (the MCP registry's schema) and against
// the repository's own layout: the OCI entry, the io.github.basitalisandhu/
// name, the packages/<name> subfolder and the packages/<name>/cmd/mcp-<name>
// main package. Run it from the repository root:
//
//	go run ./scripts/check-server-json
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf16"

	"github.com/basitalisandhu/dev-mcp-servers/internal/ajv"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

func main() {
	root, err := os.Getwd()
	if err != nil {
		fatalf("check-server-json: %v", err)
	}
	if err := run(root); err != nil {
		os.Exit(1)
	}
}

// run walks the packages directory and reports every failure; it returns an
// error when the run failed overall.
func run(root string) error {
	schema, err := readJSON(filepath.Join(root, "scripts", "server.schema.json"))
	if err != nil {
		return errCrash
	}
	schemaObj, ok := schema.(*jsval.Obj)
	if !ok {
		return errCrash
	}
	draft := ajv.DetectDraft(schemaObj)
	// A schema Ajv cannot compile aborts the whole run before any report.
	if err := ajv.CompileCheck(schema, draft); err != nil {
		return errCrash
	}

	names, err := os.ReadDir(filepath.Join(root, "packages"))
	if err != nil {
		return errCrash
	}
	sorted := make([]string, 0, len(names))
	for _, e := range names {
		sorted = append(sorted, e.Name())
	}
	sort.Strings(sorted)

	failures := 0
	for _, name := range sorted {
		dir := filepath.Join(root, "packages", name)
		server, err := readJSON(filepath.Join(dir, "server.json"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", name, err)
			failures++
			continue
		}
		problems, crashed := checkServer(name, dir, server, schema, draft)
		if crashed {
			return errCrash
		}
		if len(problems) > 0 {
			failures++
			fmt.Fprintf(os.Stderr, "%s:\n  %s\n", name, strings.Join(problems, "\n  "))
			continue
		}
		desc, _ := server.(*jsval.Obj).GetString("description")
		fmt.Printf("%s: ok (%d/100 chars)\n", name, utf16Units(desc))
	}
	if failures > 0 {
		fmt.Fprintf(os.Stderr, "%d server.json file(s) failed\n", failures)
		return errCrash
	}
	return nil
}

// errCrash reports a run that must stop immediately, the way an uncaught
// exception in the reference does: whatever was printed so far stands, the
// status is 1 and nothing more is reported.
var errCrash = fmt.Errorf("crash")

// checkServer returns the problems for one server.json, in the reference's
// order: schema errors, the name, the OCI entry, the subfolder, the main
// package. crashed reports that the run must stop (a cmd path that exists but
// cannot be listed).
func checkServer(name, dir string, server jsval.Value, schema jsval.Value, draft ajv.Draft) ([]string, bool) {
	// The reference reads properties straight off the parsed document: a null
	// document stops the whole run, the way the uncaught TypeError does.
	if server == nil {
		return nil, true
	}
	var problems []string
	if valid, errs := ajv.Validate(schema, server, draft); !valid {
		for _, e := range errs {
			path := e.InstancePath
			if path == "" {
				path = "/"
			}
			problems = append(problems, path+" "+e.Message)
		}
	}
	serverObj, _ := server.(*jsval.Obj)
	if serverObj == nil {
		serverObj = jsval.NewObj()
	}
	if n, _ := serverObj.GetString("name"); n != "io.github.basitalisandhu/"+name {
		problems = append(problems, "name should be io.github.basitalisandhu/"+name)
	}
	var oci *jsval.Obj
	if pkgs, ok := serverObj.Get("packages"); ok {
		// The reference calls .find on the value unless it is null or missing;
		// a present, non-null, non-array value stops the run.
		if pkgs != nil {
			if arr, isArr := pkgs.(*jsval.Arr); isArr {
				for i := 0; i < arr.Len(); i++ {
					entry := arr.Get(i)
					if entry == nil {
						// (null).registryType throws in the reference.
						return nil, true
					}
					if eo, isObj := entry.(*jsval.Obj); isObj {
						if t, _ := eo.GetString("registryType"); t == "oci" {
							oci = eo
							break
						}
					}
				}
			} else {
				return nil, true
			}
		}
	}
	if oci == nil {
		problems = append(problems, "no oci package entry")
	} else {
		version, _ := serverObj.GetString("version")
		want := "ghcr.io/basitalisandhu/mcp-" + name + ":" + version
		if identifier, _ := oci.GetString("identifier"); identifier != want {
			problems = append(problems, "oci identifier "+identifier+" should be "+want)
		}
		transport, _ := oci.Get("transport")
		transportObj, _ := transport.(*jsval.Obj)
		transportType, _ := transportObj.GetString("type")
		if transportType != "stdio" {
			problems = append(problems, "transport must be stdio")
		}
	}
	repository, _ := serverObj.Get("repository")
	repositoryObj, _ := repository.(*jsval.Obj)
	subfolder, _ := repositoryObj.GetString("subfolder")
	if subfolder != "packages/"+name {
		problems = append(problems, "repository.subfolder should be packages/"+name)
	}
	cmd := filepath.Join(dir, "cmd", "mcp-"+name)
	if _, statErr := os.Stat(cmd); statErr == nil {
		entries, readErr := os.ReadDir(cmd)
		if readErr != nil {
			return nil, true
		}
		hasGo := false
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".go") {
				hasGo = true
				break
			}
		}
		if !hasGo {
			problems = append(problems, "packages/"+name+"/cmd/mcp-"+name+" must hold the server's main package")
		}
	} else {
		problems = append(problems, "packages/"+name+"/cmd/mcp-"+name+" must hold the server's main package")
	}
	return problems, false
}

// readJSON reads and parses a JSON file with V8's error messages.
func readJSON(path string) (jsval.Value, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	v, parseErr := jsval.ParseBytes(data)
	if parseErr != nil {
		return nil, parseErr
	}
	return v, nil
}

// reportReadError prints a read failure the way the reference crashes: nothing
// on stdout, an error on stderr, exit status 1.
func reportReadError(err error) {
	fmt.Fprintf(os.Stderr, "check-server-json: %v\n", err)
}

// fatalSyntax reports a fatal parse failure without a Go stack trace.
func fatalSyntax(msg string) {
	fmt.Fprintf(os.Stderr, "%s\n", msg)
}

// utf16Units counts the UTF-16 code units in s, which is what JavaScript's
// String.prototype.length reports.
func utf16Units(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

var _ = utf16.Encode
