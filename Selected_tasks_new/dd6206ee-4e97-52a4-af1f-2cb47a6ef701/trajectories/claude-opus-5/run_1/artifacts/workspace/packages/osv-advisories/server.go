package osvadvisories

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
	"github.com/basitalisandhu/dev-mcp-servers/internal/nodefs"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "osv-advisories"
	ServerVersion = "0.1.0"
)

// MaxLockfileBytes is the largest lockfile the scanner reads from disk.
const MaxLockfileBytes = 10 * 1024 * 1024

var advisoryID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.:_\-]*$`)

var network = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: true}

func ecosystemParam(name string) *mcp.Param {
	return mcp.Str(name).Len(1, 40).Desc(fmt.Sprintf("OSV ecosystem name, case-insensitive. One of: %s.", strings.Join(Ecosystems, ", ")))
}

func nameParam(name string) *mcp.Param {
	return mcp.Str(name).Len(1, 300).Desc("Package name as the ecosystem spells it (npm scope included, Go module path, PyPI project name).")
}

func versionParam(name string) *mcp.Param {
	return mcp.Str(name).Len(1, 100).Desc("Exact installed version. For Go, with or without the leading v.")
}

// NewServer builds the osv-advisories MCP server around a client.
func NewServer(client *Client) *mcp.Server {
	if client == nil {
		client = NewClient()
	}
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Looks up known vulnerabilities in the OSV.dev database (https://osv.dev) by package name, version and ecosystem. " +
			"query_package returns full advisories for one package; query_batch returns advisory ids for many; scan_lockfile parses a " +
			"package-lock.json, requirements.txt, poetry.lock or go.sum and batch-queries every pinned dependency; get_vulnerability fetches one advisory by id. " +
			"The server only contacts api.osv.dev. Results reflect the OSV database at query time and do not prove a package is safe.",
		Tools: []*mcp.Tool{
			{
				Name:  "query_package",
				Title: "Query OSV for one package",
				Description: "Return the OSV advisories affecting one package at one version (or every known advisory for the package when version is omitted). " +
					"Each advisory carries its id, aliases such as CVE ids, summary, severity, affected ranges, fixed versions and reference URLs. " +
					"Calls POST https://api.osv.dev/v1/query.",
				Params: []*mcp.Param{
					ecosystemParam("ecosystem"),
					nameParam("name"),
					versionParam("version").Optional(),
				},
				Annotations: network,
				Handler:     func(args mcp.Args) mcp.Result { return queryPackageTool(client, args) },
			},
			{
				Name:  "query_batch",
				Title: "Query OSV for many packages",
				Description: fmt.Sprintf("Return, for each package in the list (up to %d), the ids of OSV advisories that affect it. Ids only; call get_vulnerability for details. ", MaxBatchQueries) +
					"Calls POST https://api.osv.dev/v1/querybatch in chunks of 100.",
				Params: []*mcp.Param{
					mcp.Array("packages", mcp.Object("", ecosystemParam("ecosystem"), nameParam("name"), versionParam("version").Optional())).
						Items(1, MaxBatchQueries),
				},
				Annotations: network,
				Handler:     func(args mcp.Args) mcp.Result { return queryBatchTool(client, args) },
			},
			{
				Name:  "scan_lockfile",
				Title: "Scan a lockfile against OSV",
				Description: "Parse a lockfile and batch-query OSV for every exactly pinned dependency in it. Supported formats: package-lock.json (lockfileVersion 1 to 3), " +
					"requirements.txt (only == pins are queried; other specifiers are listed as skipped), poetry.lock and go.sum (basic: every module line, leading v removed). " +
					fmt.Sprintf("Supply either path (a local file up to %d bytes) or content (the file text). Format is detected from the file name and content unless given. ", MaxLockfileBytes) +
					"Returns the packages with advisories, the ids per package, the skipped entries and counts. With include_details, fetches up to 20 advisories in full.",
				Params: []*mcp.Param{
					mcp.Str("path").Len(1, 4096).Optional().Desc("Path to the lockfile on this machine."),
					mcp.Str("content").Len(1, MaxLockfileBytes).Optional().Desc("Lockfile text, as an alternative to path."),
					mcp.Str("filename").MaxLen(255).Optional().Desc("Original file name, used for format detection when content is supplied."),
					mcp.Enum("format", LockfileFormats...).Optional(),
					mcp.Bool("include_details").Optional().Desc("Also fetch the first 20 advisories in full. Default false."),
				},
				Annotations: network,
				Handler:     func(args mcp.Args) mcp.Result { return scanLockfileTool(client, args) },
			},
			{
				Name:  "get_vulnerability",
				Title: "Get one OSV advisory",
				Description: "Fetch one advisory by OSV id (for example GHSA-xxxx-xxxx-xxxx, PYSEC-2023-1, GO-2024-1234, or a CVE id that OSV aliases). " +
					"Returns the summary plus the raw OSV record. Calls GET https://api.osv.dev/v1/vulns/{id}.",
				Params:      []*mcp.Param{mcp.Str("id").Len(3, 100).Pattern(advisoryID, "advisory ids contain letters, digits, dots, colons, underscores and dashes")},
				Annotations: network,
				Handler:     func(args mcp.Args) mcp.Result { return getVulnerabilityTool(client, args) },
			},
		},
	}
}

func queryPackageTool(client *Client, args mcp.Args) mcp.Result {
	eco, ok := NormaliseEcosystem(args.Str("ecosystem"))
	if !ok {
		return mcp.Failf("Unknown ecosystem %s. Known: %s.", jsval.Quote(args.Str("ecosystem")), strings.Join(Ecosystems, ", "))
	}
	vulns, err := client.QueryPackage(PackageQuery{Ecosystem: eco, Name: args.Str("name"), Version: args.Str("version")})
	if err != nil {
		return mcp.Fail(err.Error())
	}
	summaries := make([]jsval.Value, 0, len(vulns))
	for _, v := range vulns {
		summaries = append(summaries, Summarise(v))
	}
	version := jsval.NullValue()
	if args.Has("version") {
		version = jsval.S(args.Str("version"))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("ecosystem", jsval.S(eco)),
		jsval.P("name", jsval.S(args.Str("name"))),
		jsval.P("version", version),
		jsval.P("count", jsval.I(len(vulns))),
		jsval.P("vulnerabilities", jsval.A(summaries...)),
	))
}

func queryBatchTool(client *Client, args mcp.Args) mcp.Result {
	packages := args.Value("packages").Items()
	queries := make([]PackageQuery, 0, len(packages))
	for _, p := range packages {
		eco, ok := NormaliseEcosystem(p.Get("ecosystem").Str())
		if !ok {
			return mcp.Failf("Unknown ecosystem %s for %s. Known: %s.",
				jsval.Quote(p.Get("ecosystem").Str()), p.Get("name").Str(), strings.Join(Ecosystems, ", "))
		}
		queries = append(queries, PackageQuery{Ecosystem: eco, Name: p.Get("name").Str(), Version: p.Get("version").Str()})
	}
	results, err := client.QueryBatch(queries)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	affected := 0
	rows := make([]jsval.Value, 0, len(queries))
	for i, q := range queries {
		version := jsval.NullValue()
		if q.Version != "" {
			version = jsval.S(q.Version)
		}
		if len(results[i]) > 0 {
			affected++
		}
		rows = append(rows, jsval.O(
			jsval.P("ecosystem", jsval.S(q.Ecosystem)),
			jsval.P("name", jsval.S(q.Name)),
			jsval.P("version", version),
			jsval.P("vulnerability_ids", jsval.Strings(results[i])),
		))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("queried", jsval.I(len(rows))),
		jsval.P("affected", jsval.I(affected)),
		jsval.P("results", jsval.A(rows...)),
	))
}

func skippedValue(list []SkippedEntry) jsval.Value {
	items := make([]jsval.Value, 0, len(list))
	for _, s := range list {
		items = append(items, jsval.O(
			jsval.P("entry", jsval.S(s.Entry)),
			jsval.P("reason", jsval.S(s.Reason)),
		))
	}
	return jsval.A(items...)
}

func scanLockfileTool(client *Client, args mcp.Args) mcp.Result {
	hasPath := args.Str("path") != ""
	hasContent := args.Str("content") != ""
	if (hasPath && hasContent) || (!hasPath && !hasContent) {
		return mcp.Fail("Supply exactly one of path or content.")
	}
	text := args.Str("content")
	name := args.Str("filename")
	hasName := args.Has("filename")
	if hasPath {
		abs := nodefs.Resolve(args.Str("path"))
		info, err := nodefs.Stat(abs)
		if err != nil {
			return mcp.Failf("Cannot read %s: %s", abs, err)
		}
		if !info.Mode().IsRegular() {
			return mcp.Failf("%s is not a file.", abs)
		}
		if info.Size() > MaxLockfileBytes {
			return mcp.Failf("%s is %d bytes; the limit is %d.", abs, info.Size(), MaxLockfileBytes)
		}
		data, err := nodefs.ReadFile(abs)
		if err != nil {
			return mcp.Failf("Cannot read %s: %s", abs, err)
		}
		text = string(data)
		if !hasName {
			name = abs
			hasName = true
		}
	}
	format := args.Str("format")
	if format == "" {
		detected, ok := DetectFormat(name, hasName, text)
		if !ok {
			return mcp.Failf("Could not detect the lockfile format. Pass format as one of %s.", strings.Join(LockfileFormats, ", "))
		}
		format = detected
	}
	parsed, err := ParseLockfile(text, format)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	if len(parsed.Packages) == 0 {
		return mcp.JSONResult(jsval.O(
			jsval.P("format", jsval.S(format)),
			jsval.P("packages", jsval.I(0)),
			jsval.P("skipped", skippedValue(parsed.Skipped)),
			jsval.P("affected", jsval.A()),
			jsval.P("note", jsval.S("No exactly pinned packages found.")),
		))
	}
	if len(parsed.Packages) > MaxBatchQueries {
		return mcp.Failf("%d packages found; the limit is %d per scan.", len(parsed.Packages), MaxBatchQueries)
	}
	queries := make([]PackageQuery, 0, len(parsed.Packages))
	for _, p := range parsed.Packages {
		queries = append(queries, PackageQuery{Ecosystem: p.Ecosystem, Name: p.Name, Version: p.Version})
	}
	results, err := client.QueryBatch(queries)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	affected := []jsval.Value{}
	ids := []string{}
	seen := map[string]bool{}
	for i, p := range parsed.Packages {
		if len(results[i]) == 0 {
			continue
		}
		affected = append(affected, jsval.O(
			jsval.P("ecosystem", jsval.S(p.Ecosystem)),
			jsval.P("name", jsval.S(p.Name)),
			jsval.P("version", jsval.S(p.Version)),
			jsval.P("vulnerability_ids", jsval.Strings(results[i])),
		))
		for _, id := range results[i] {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	details := jsval.Undef()
	truncated := jsval.Undef()
	if args.BoolOr("include_details", false) {
		list := []jsval.Value{}
		for i, id := range ids {
			if i >= 20 {
				break
			}
			record, found, err := client.GetVulnerability(id)
			if err != nil {
				return mcp.Fail(err.Error())
			}
			if found {
				list = append(list, Summarise(record))
			}
		}
		details = jsval.A(list...)
		truncated = jsval.B(len(ids) > 20)
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("format", jsval.S(format)),
		jsval.P("packages", jsval.I(len(parsed.Packages))),
		jsval.P("affected_packages", jsval.I(len(affected))),
		jsval.P("distinct_advisories", jsval.I(len(ids))),
		jsval.P("affected", jsval.A(affected...)),
		jsval.P("skipped", skippedValue(parsed.Skipped)),
		jsval.P("details", details),
		jsval.P("details_truncated", truncated),
	))
}

func getVulnerabilityTool(client *Client, args mcp.Args) mcp.Result {
	id := args.Str("id")
	record, found, err := client.GetVulnerability(id)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	if !found {
		return mcp.Failf("OSV has no advisory with id %s.", jsval.Quote(id))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("summary", Summarise(record)),
		jsval.P("record", record),
	))
}
