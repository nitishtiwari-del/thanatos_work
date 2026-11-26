package osvadvisories

import (
	"fmt"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName       = "osv-advisories"
	ServerVersion    = "0.1.0"
	MaxLockfileBytes = 10 * 1024 * 1024
)

func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: jsval.MustStringify(value, 1)}
}

func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

// networkAnnotations marks the tools read-only but reaching the network.
func networkAnnotations() *jsval.Obj {
	annotations := jsval.NewObj()
	annotations.Set("readOnlyHint", true)
	annotations.Set("destructiveHint", false)
	annotations.Set("idempotentHint", true)
	annotations.Set("openWorldHint", true)
	return annotations
}

// NewServer wires the four tools in the original's order.
func NewServer() *mcpserver.Server {
	return NewServerWithOptions(Options{})
}

// NewServerWithOptions lets tests inject the fetch.
func NewServerWithOptions(options Options) *mcpserver.Server {
	client := NewClient(options)
	server := mcpserver.New(ServerName, ServerVersion,
		"Looks up known vulnerabilities in the OSV.dev database (https://osv.dev) by package name, version and ecosystem. "+
			"query_package returns full advisories for one package; query_batch returns advisory ids for many; scan_lockfile parses a "+
			"package-lock.json, requirements.txt, poetry.lock or go.sum and batch-queries every pinned dependency; get_vulnerability fetches one advisory by id. "+
			"The server only contacts api.osv.dev. Results reflect the OSV database at query time and do not prove a package is safe.")

	ecosystemSchema := mcpserver.String().Min(1).Max(40).Describe("OSV ecosystem name, case-insensitive. One of: " + strings.Join(Ecosystems, ", ") + ".")
	nameSchema := mcpserver.String().Min(1).Max(300).Describe("Package name as the ecosystem spells it (npm scope included, Go module path, PyPI project name).")
	versionSchema := mcpserver.String().Min(1).Max(100).Describe("Exact installed version. For Go, with or without the leading v.")

	server.RegisterTool(&mcpserver.Tool{
		Name:  "query_package",
		Title: "Query OSV for one package",
		Description: "Return the OSV advisories affecting one package at one version (or every known advisory for the package when version is omitted). " +
			"Each advisory carries its id, aliases such as CVE ids, summary, severity, affected ranges, fixed versions and reference URLs. " +
			"Calls POST https://api.osv.dev/v1/query.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "ecosystem", Schema: ecosystemSchema},
			mcpserver.Field{Name: "name", Schema: nameSchema},
			mcpserver.Field{Name: "version", Schema: versionSchema.Optional()},
		),
		Annotations: networkAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			ecosystem, _ := args.GetString("ecosystem")
			name, _ := args.GetString("name")
			version, _ := args.GetString("version")
			eco, ok := NormaliseEcosystem(ecosystem)
			if !ok {
				return failResult(fmt.Sprintf("Unknown ecosystem %s. Known: %s.", jsQuote(ecosystem), strings.Join(Ecosystems, ", "))), nil
			}
			vulns, err := client.QueryPackage(PackageQuery{Ecosystem: eco, Name: name, Version: version})
			if err != nil {
				return failResult(err.Error()), nil
			}
			result := jsval.NewObj()
			result.Set("ecosystem", eco)
			result.Set("name", name)
			if version == "" {
				result.Set("version", nil)
			} else {
				result.Set("version", version)
			}
			result.Set("count", float64(len(vulns)))
			vulnerabilities := &jsval.Arr{}
			for _, v := range vulns {
				if entry, isObj := v.(*jsval.Obj); isObj {
					vulnerabilities.Append(Summarise(entry))
				}
			}
			result.Set("vulnerabilities", vulnerabilities)
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "query_batch",
		Title: "Query OSV for many packages",
		Description: fmt.Sprintf("Return, for each package in the list (up to %d), the ids of OSV advisories that affect it. Ids only; call get_vulnerability for details. "+
			"Calls POST https://api.osv.dev/v1/querybatch in chunks of 100.", MaxBatchQueries),
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "packages", Schema: mcpserver.Array(mcpserver.Object(
				mcpserver.Field{Name: "ecosystem", Schema: ecosystemSchema},
				mcpserver.Field{Name: "name", Schema: nameSchema},
				mcpserver.Field{Name: "version", Schema: versionSchema.Optional()},
			)).Min(1).Max(MaxBatchQueries)},
		),
		Annotations: networkAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			packagesRaw, _ := args.Get("packages")
			packages, _ := packagesRaw.(*jsval.Arr)
			queries := []PackageQuery{}
			for _, raw := range packages.Items {
				entry, _ := raw.(*jsval.Obj)
				ecosystem, _ := entry.GetString("ecosystem")
				name, _ := entry.GetString("name")
				version, _ := entry.GetString("version")
				eco, ok := NormaliseEcosystem(ecosystem)
				if !ok {
					return failResult(fmt.Sprintf("Unknown ecosystem %s for %s. Known: %s.", jsQuote(ecosystem), name, strings.Join(Ecosystems, ", "))), nil
				}
				queries = append(queries, PackageQuery{Ecosystem: eco, Name: name, Version: version})
			}
			results, err := client.QueryBatch(queries)
			if err != nil {
				return failResult(err.Error()), nil
			}
			rows := &jsval.Arr{}
			affected := 0
			for i, query := range queries {
				row := jsval.NewObj()
				row.Set("ecosystem", query.Ecosystem)
				row.Set("name", query.Name)
				if query.Version == "" {
					row.Set("version", nil)
				} else {
					row.Set("version", query.Version)
				}
				ids := &jsval.Arr{}
				for _, id := range results[i] {
					ids.Append(id)
				}
				row.Set("vulnerability_ids", ids)
				rows.Append(row)
				if len(results[i]) > 0 {
					affected++
				}
			}
			result := jsval.NewObj()
			result.Set("queried", float64(len(queries)))
			result.Set("affected", float64(affected))
			result.Set("results", rows)
			return jsonResult(result), nil
		},
	})

	registerScanAndFetch(server, client)
	return server
}
