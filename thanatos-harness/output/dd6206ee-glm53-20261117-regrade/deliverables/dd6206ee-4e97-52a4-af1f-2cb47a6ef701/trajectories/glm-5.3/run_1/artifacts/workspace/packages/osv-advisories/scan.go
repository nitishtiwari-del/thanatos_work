package osvadvisories

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// registerScanAndFetch wires scan_lockfile and get_vulnerability, sharing the
// field schemas with query_package.
func registerScanAndFetch(server *mcpserver.Server, client *Client) {
	server.RegisterTool(&mcpserver.Tool{
		Name:  "scan_lockfile",
		Title: "Scan a lockfile against OSV",
		Description: "Parse a lockfile and batch-query OSV for every exactly pinned dependency in it. Supported formats: package-lock.json (lockfileVersion 1 to 3), " +
			"requirements.txt (only == pins are queried; other specifiers are listed as skipped), poetry.lock and go.sum (basic: every module line, leading v removed). " +
			fmt.Sprintf("Supply either path (a local file up to %d bytes) or content (the file text). Format is detected from the file name and content unless given. ", MaxLockfileBytes) +
			"Returns the packages with advisories, the ids per package, the skipped entries and counts. With include_details, fetches up to 20 advisories in full.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "path", Schema: mcpserver.String().Min(1).Max(4096).Optional().Describe("Path to the lockfile on this machine.")},
			mcpserver.Field{Name: "content", Schema: mcpserver.String().Min(1).Max(MaxLockfileBytes).Optional().Describe("Lockfile text, as an alternative to path.")},
			mcpserver.Field{Name: "filename", Schema: mcpserver.String().Max(255).Optional().Describe("Original file name, used for format detection when content is supplied.")},
			mcpserver.Field{Name: "format", Schema: mcpserver.Enum(LockfileFormats...).Optional()},
			mcpserver.Field{Name: "include_details", Schema: mcpserver.Boolean().Optional().Describe("Also fetch the first 20 advisories in full. Default false.")},
		),
		Annotations: networkAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			path, hasPath := args.GetString("path")
			content, hasContent := args.GetString("content")
			filename, _ := args.GetString("filename")
			format, _ := args.GetString("format")
			includeDetails, _ := args.GetBool("include_details")
			if (hasPath && hasContent) || (!hasPath && !hasContent) {
				return failResult("Supply exactly one of path or content."), nil
			}
			text := content
			name := filename
			if hasPath {
				abs := absPath(path)
				info, err := os.Stat(abs)
				if err != nil {
					return failResult(fmt.Sprintf("Cannot read %s: %s", abs, statErrorMessage(err, abs))), nil
				}
				if info.IsDir() {
					return failResult(fmt.Sprintf("%s is not a file.", abs)), nil
				}
				if info.Size() > MaxLockfileBytes {
					return failResult(fmt.Sprintf("%s is %d bytes; the limit is %d.", abs, info.Size(), MaxLockfileBytes)), nil
				}
				data, readErr := os.ReadFile(abs)
				if readErr != nil {
					return failResult(fmt.Sprintf("Cannot read %s: %s", abs, readErrorMessage(readErr, abs))), nil
				}
				text = string(data)
				if name == "" {
					name = abs
				}
			}
			lockFormat := format
			if lockFormat == "" {
				detected, ok := DetectFormat(name, text)
				if !ok {
					return failResult(fmt.Sprintf("Could not detect the lockfile format. Pass format as one of %s.", strings.Join(LockfileFormats, ", "))), nil
				}
				lockFormat = detected
			}
			parsed, err := ParseLockfile(text, lockFormat)
			if err != nil {
				return failResult(err.Error()), nil
			}
			if len(parsed.Packages) == 0 {
				result := jsval.NewObj()
				result.Set("format", lockFormat)
				result.Set("packages", float64(0))
				result.Set("skipped", skippedArray(parsed.Skipped))
				result.Set("affected", &jsval.Arr{})
				result.Set("note", "No exactly pinned packages found.")
				return jsonResult(result), nil
			}
			if len(parsed.Packages) > MaxBatchQueries {
				return failResult(fmt.Sprintf("%d packages found; the limit is %d per scan.", len(parsed.Packages), MaxBatchQueries)), nil
			}
			queries := make([]PackageQuery, 0, len(parsed.Packages))
			for _, p := range parsed.Packages {
				queries = append(queries, PackageQuery{Ecosystem: p.Ecosystem, Name: p.Name, Version: p.Version})
			}
			results, err := client.QueryBatch(queries)
			if err != nil {
				return failResult(err.Error()), nil
			}
			affectedArr := &jsval.Arr{}
			seen := map[string]bool{}
			ids := []string{}
			for i, p := range parsed.Packages {
				pids := results[i]
				if len(pids) == 0 {
					continue
				}
				row := jsval.NewObj()
				row.Set("ecosystem", p.Ecosystem)
				row.Set("name", p.Name)
				row.Set("version", p.Version)
				idsArr := &jsval.Arr{}
				for _, id := range pids {
					idsArr.Append(id)
					if !seen[id] {
						seen[id] = true
						ids = append(ids, id)
					}
				}
				row.Set("vulnerability_ids", idsArr)
				affectedArr.Append(row)
			}
			result := jsval.NewObj()
			result.Set("format", lockFormat)
			result.Set("packages", float64(len(parsed.Packages)))
			result.Set("affected_packages", float64(affectedArr.Len()))
			result.Set("distinct_advisories", float64(len(ids)))
			result.Set("affected", affectedArr)
			result.Set("skipped", skippedArray(parsed.Skipped))
			if includeDetails {
				details := &jsval.Arr{}
				for _, id := range ids {
					if details.Len() >= 20 {
						break
					}
					v, err := client.GetVulnerability(id)
					if err != nil {
						return failResult(err.Error()), nil
					}
					if entry, isObj := v.(*jsval.Obj); isObj {
						details.Append(Summarise(entry))
					}
				}
				result.Set("details", details)
				result.Set("details_truncated", len(ids) > 20)
			}
			return jsonResult(result), nil
		},
	})

	idPattern := regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.:_-]*$`)
	server.RegisterTool(&mcpserver.Tool{
		Name:  "get_vulnerability",
		Title: "Get one OSV advisory",
		Description: "Fetch one advisory by OSV id (for example GHSA-xxxx-xxxx-xxxx, PYSEC-2023-1, GO-2024-1234, or a CVE id that OSV aliases). " +
			"Returns the summary plus the raw OSV record. Calls GET https://api.osv.dev/v1/vulns/{id}.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "id", Schema: mcpserver.String().Min(3).Max(100).Regex(idPattern, "advisory ids contain letters, digits, dots, colons, underscores and dashes")},
		),
		Annotations: networkAnnotations(),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			id, _ := args.GetString("id")
			v, err := client.GetVulnerability(id)
			if err != nil {
				return failResult(err.Error()), nil
			}
			if v == nil {
				return failResult(fmt.Sprintf("OSV has no advisory with id %s.", jsQuote(id))), nil
			}
			record, _ := v.(*jsval.Obj)
			result := jsval.NewObj()
			result.Set("summary", Summarise(record))
			result.Set("record", v)
			return jsonResult(result), nil
		},
	})
}

// skippedArray renders skipped entries in the original's key order.
func skippedArray(skipped []Skipped) *jsval.Arr {
	out := &jsval.Arr{}
	for _, entry := range skipped {
		o := jsval.NewObj()
		o.Set("entry", entry.Entry)
		o.Set("reason", entry.Reason)
		out.Append(o)
	}
	return out
}

// absPath resolves a path the way node's resolve does.
func absPath(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return filepath.Clean(p)
	}
	return filepath.Join(cwd, p)
}

// statErrorMessage words an os error the way node's message reads.
func statErrorMessage(err error, path string) string {
	if os.IsNotExist(err) {
		return "ENOENT: no such file or directory, stat '" + path + "'"
	}
	if os.IsPermission(err) {
		return "EACCES: permission denied, stat '" + path + "'"
	}
	return err.Error()
}

// readErrorMessage words a read error the way node's message reads.
func readErrorMessage(err error, path string) string {
	if os.IsNotExist(err) {
		return "ENOENT: no such file or directory, open '" + path + "'"
	}
	if os.IsPermission(err) {
		return "EACCES: permission denied, open '" + path + "'"
	}
	return err.Error()
}

// jsQuote quotes a string the way JSON.stringify does.
func jsQuote(s string) string {
	text, err := jsval.Stringify(s, 0)
	if err != nil {
		return `"` + s + `"`
	}
	return text
}
