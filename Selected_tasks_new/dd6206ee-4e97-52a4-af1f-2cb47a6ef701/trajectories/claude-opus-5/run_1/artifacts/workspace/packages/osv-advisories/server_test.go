package osvadvisories

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

func args(pairs ...jsval.Pair) jsval.Value { return jsval.O(pairs...) }

// ghsa is the advisory the fake OSV answers with.
const ghsa = `{
 "id": "GHSA-test-0001",
 "summary": "Prototype pollution in example",
 "aliases": ["CVE-2020-0001"],
 "published": "2020-01-01T00:00:00Z",
 "modified": "2021-01-01T00:00:00Z",
 "severity": [{"type": "CVSS_V3", "score": "CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"}],
 "affected": [{"package": {"ecosystem": "npm", "name": "example"}, "ranges": [{"type": "SEMVER", "events": [{"introduced": "0"}, {"fixed": "1.2.3"}]}]}],
 "references": [{"type": "ADVISORY", "url": "https://example.com/advisory"}],
 "database_specific": {"severity": "HIGH"}
}`

type recordedCall struct {
	URL    string
	Method string
	Body   jsval.Value
}

// fakeFetch answers api.osv.dev only and records every request.
func fakeFetch(t *testing.T, calls *[]recordedCall) Fetcher {
	t.Helper()
	return func(req Request) (*Response, error) {
		call := recordedCall{URL: req.URL, Method: req.Method}
		if req.Body != nil {
			parsed, err := jsval.Parse(string(req.Body))
			if err != nil {
				t.Fatalf("the client sent a body that is not JSON: %v", err)
			}
			call.Body = parsed
		}
		*calls = append(*calls, call)
		if !strings.HasPrefix(req.URL, OsvOrigin) {
			t.Fatalf("request URL = %q, want it to start with %q", req.URL, OsvOrigin)
		}
		path := strings.TrimPrefix(req.URL, OsvOrigin)
		switch {
		case path == "/v1/query":
			if call.Body.Get("package").Get("name").Str() == "example" {
				return jsonResponse(`{"vulns":[` + ghsa + `]}`), nil
			}
			return jsonResponse(`{}`), nil
		case path == "/v1/querybatch":
			results := []string{}
			for _, q := range call.Body.Get("queries").Items() {
				name := q.Get("package").Get("name").Str()
				if name == "example" || name == "lodash" {
					results = append(results, `{"vulns":[{"id":"GHSA-test-0001","modified":"x"}]}`)
				} else {
					results = append(results, `{}`)
				}
			}
			return jsonResponse(`{"results":[` + strings.Join(results, ",") + `]}`), nil
		case path == "/v1/vulns/GHSA-test-0001":
			return jsonResponse(ghsa), nil
		case strings.HasPrefix(path, "/v1/vulns/"):
			return &Response{Status: 404, ContentLength: -1, Body: []byte("not found")}, nil
		}
		return &Response{Status: 500, ContentLength: -1, Body: []byte("boom")}, nil
	}
}

func jsonResponse(body string) *Response {
	return &Response{Status: 200, ContentLength: len(body), Body: []byte(body)}
}

func TestExposesTheFourDocumentedToolsAllReadOnly(t *testing.T) {
	c := mcptest.Connect(t, NewServer(NewClient()))
	tools := c.ListTools()
	names := []string{}
	for _, tool := range tools {
		names = append(names, tool.Name)
		mcptest.Equal(t, "tools/list "+tool.Name+" annotations.readOnlyHint", tool.Annotations.Get("readOnlyHint").Bool(), true)
	}
	sort.Strings(names)
	mcptest.EqualSlice(t, "tools/list names sorted", names, []string{"get_vulnerability", "query_batch", "query_package", "scan_lockfile"})
	mcptest.Equal(t, "initialize serverInfo.name", c.ServerName(), ServerName)
}

func TestQueryPackageNormalisesTheEcosystemAndSummarisesAdvisories(t *testing.T) {
	mcptest.RequireInProcess(t)
	var calls []recordedCall
	c := mcptest.Connect(t, NewServer(&Client{Fetch: fakeFetch(t, &calls)}))
	r := c.CallJSON("query_package", args(
		jsval.P("ecosystem", jsval.S("NPM")),
		jsval.P("name", jsval.S("example")),
		jsval.P("version", jsval.S("1.0.0")),
	))
	mcptest.Equal(t, "query_package ecosystem", r.Get("ecosystem").Str(), "npm")
	mcptest.Equal(t, "query_package count", int(r.Get("count").Num()), 1)
	first := r.Get("vulnerabilities").Items()[0]
	mcptest.Equal(t, "query_package vulnerabilities[0].id", first.Get("id").Str(), "GHSA-test-0001")
	mcptest.EqualSlice(t, "query_package vulnerabilities[0].fixed_versions", mcptest.StringsOf(first.Get("fixed_versions")), []string{"1.2.3"})
	mcptest.EqualSlice(t, "query_package vulnerabilities[0].aliases", mcptest.StringsOf(first.Get("aliases")), []string{"CVE-2020-0001"})
	mcptest.AnyMatch(t, "query_package vulnerabilities[0].severity", mcptest.StringsOf(first.Get("severity")), "^CVSS_V3")
	mcptest.Equal(t, "the first OSV call method", calls[0].Method, "POST")
	mcptest.Equal(t, "the first OSV call body", calls[0].Body.Stringify(0), `{"package":{"name":"example","ecosystem":"npm"},"version":"1.0.0"}`)

	none := c.CallJSON("query_package", args(
		jsval.P("ecosystem", jsval.S("pypi")),
		jsval.P("name", jsval.S("clean")),
	))
	mcptest.Equal(t, "query_package count for a clean package", int(none.Get("count").Num()), 0)
	bad := c.Call("query_package", args(
		jsval.P("ecosystem", jsval.S("maven-central")),
		jsval.P("name", jsval.S("x")),
	))
	mcptest.True(t, "query_package with an unknown ecosystem isError", bad.IsError)
	mcptest.Match(t, "query_package unknown ecosystem message", bad.Text, "Unknown ecosystem")
}

func TestQueryBatchReturnsIdsPerPackageInOrder(t *testing.T) {
	mcptest.RequireInProcess(t)
	var calls []recordedCall
	c := mcptest.Connect(t, NewServer(&Client{Fetch: fakeFetch(t, &calls)}))
	r := c.CallJSON("query_batch", args(jsval.P("packages", jsval.A(
		jsval.O(jsval.P("ecosystem", jsval.S("npm")), jsval.P("name", jsval.S("clean")), jsval.P("version", jsval.S("1.0.0"))),
		jsval.O(jsval.P("ecosystem", jsval.S("npm")), jsval.P("name", jsval.S("example")), jsval.P("version", jsval.S("1.0.0"))),
	))))
	mcptest.Equal(t, "query_batch queried", int(r.Get("queried").Num()), 2)
	mcptest.Equal(t, "query_batch affected", int(r.Get("affected").Num()), 1)
	rows := r.Get("results").Items()
	mcptest.EqualSlice(t, "query_batch results[0].vulnerability_ids", mcptest.StringsOf(rows[0].Get("vulnerability_ids")), []string{})
	mcptest.EqualSlice(t, "query_batch results[1].vulnerability_ids", mcptest.StringsOf(rows[1].Get("vulnerability_ids")), []string{"GHSA-test-0001"})
	mcptest.Equal(t, "the first OSV call URL", calls[0].URL, "https://api.osv.dev/v1/querybatch")
	empty := c.Call("query_batch", args(jsval.P("packages", jsval.A())))
	mcptest.True(t, "query_batch with an empty list isError", empty.IsError)
}

func TestScanLockfileParsesAPackageLockJsonFromDiskAndARequirementsTxtFromContent(t *testing.T) {
	mcptest.RequireInProcess(t)
	var calls []recordedCall
	c := mcptest.Connect(t, NewServer(&Client{Fetch: fakeFetch(t, &calls)}))
	dir := t.TempDir()
	lock := filepath.Join(dir, "package-lock.json")
	content := `{"name":"app","lockfileVersion":3,"packages":{"":{"name":"app"},"node_modules/lodash":{"version":"4.17.20"},"node_modules/a/node_modules/b":{"version":"2.0.0"},"packages/ws":{"link":true}}}`
	if err := os.WriteFile(lock, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) failed: %v", lock, err)
	}
	r := c.CallJSON("scan_lockfile", args(jsval.P("path", jsval.S(lock)), jsval.P("include_details", jsval.B(true))))
	mcptest.Equal(t, "scan_lockfile format", r.Get("format").Str(), "package-lock")
	mcptest.Equal(t, "scan_lockfile packages", int(r.Get("packages").Num()), 2)
	mcptest.Equal(t, "scan_lockfile affected_packages", int(r.Get("affected_packages").Num()), 1)
	mcptest.Equal(t, "scan_lockfile affected[0].name", r.Get("affected").Items()[0].Get("name").Str(), "lodash")
	mcptest.Equal(t, "scan_lockfile details[0].id", r.Get("details").Items()[0].Get("id").Str(), "GHSA-test-0001")
	mcptest.Equal(t, "scan_lockfile skipped", r.Get("skipped").Stringify(0), `[{"entry":"packages/ws","reason":"workspace link"}]`)

	req := c.CallJSON("scan_lockfile", args(
		jsval.P("content", jsval.S("# deps\nrequests==2.31.0\nflask>=2.0\nexample[extra]==1.0 ; python_version<'3'\n-r other.txt\n")),
		jsval.P("filename", jsval.S("requirements.txt")),
	))
	mcptest.Equal(t, "scan_lockfile requirements format", req.Get("format").Str(), "requirements")
	mcptest.Equal(t, "scan_lockfile requirements packages", int(req.Get("packages").Num()), 2)
	mcptest.Equal(t, "scan_lockfile requirements skipped", len(req.Get("skipped").Items()), 2)
	mcptest.Equal(t, "scan_lockfile requirements affected_packages", int(req.Get("affected_packages").Num()), 1)

	both := c.Call("scan_lockfile", args(jsval.P("content", jsval.S("x")), jsval.P("path", jsval.S(lock))))
	mcptest.True(t, "scan_lockfile with both content and path isError", both.IsError)
	missing := c.Call("scan_lockfile", args(jsval.P("path", jsval.S(filepath.Join(dir, "nope.lock")))))
	mcptest.True(t, "scan_lockfile with a missing path isError", missing.IsError)
}

func TestGetVulnerabilityReturnsTheRecordOrAClearError(t *testing.T) {
	mcptest.RequireInProcess(t)
	var calls []recordedCall
	c := mcptest.Connect(t, NewServer(&Client{Fetch: fakeFetch(t, &calls)}))
	r := c.CallJSON("get_vulnerability", args(jsval.P("id", jsval.S("GHSA-test-0001"))))
	mcptest.Equal(t, "get_vulnerability summary.id", r.Get("summary").Get("id").Str(), "GHSA-test-0001")
	mcptest.Equal(t, "get_vulnerability record.summary", r.Get("record").Get("summary").Str(), "Prototype pollution in example")
	missing := c.Call("get_vulnerability", args(jsval.P("id", jsval.S("GHSA-nope"))))
	mcptest.True(t, "get_vulnerability with an unknown id isError", missing.IsError)
	invalid := c.Call("get_vulnerability", args(jsval.P("id", jsval.S("../x"))))
	mcptest.True(t, "get_vulnerability with an invalid id isError", invalid.IsError)
}

func TestClientRefusesOtherOriginsOversizedBodiesAndSurfacesHTTPErrors(t *testing.T) {
	oversized := &Client{MaxResponseBytes: 50, Fetch: func(Request) (*Response, error) {
		body := strings.Repeat("x", 100)
		return &Response{Status: 200, ContentLength: len(body), Body: []byte(body)}, nil
	}}
	if _, _, err := oversized.GetVulnerability("GHSA-a"); err == nil {
		t.Errorf("GetVulnerability with an oversized body returned no error, want one mentioning the 50 byte limit")
	} else {
		mcptest.Match(t, "GetVulnerability oversized body error", err.Error(), "exceeds the 50 byte limit")
	}

	down := &Client{Fetch: func(Request) (*Response, error) {
		return &Response{Status: 503, ContentLength: 4, Body: []byte("down")}, nil
	}}
	if _, err := down.QueryPackage(PackageQuery{Ecosystem: "npm", Name: "x"}); err == nil {
		t.Errorf("QueryPackage against a 503 returned no error, want one mentioning \"responded 503\"")
	} else {
		mcptest.Match(t, "QueryPackage 503 error", err.Error(), "responded 503")
	}

	timeout := &Client{Fetch: func(Request) (*Response, error) { return nil, fmt.Errorf("timeout") }}
	if _, err := timeout.QueryBatch([]PackageQuery{{Ecosystem: "npm", Name: "x"}}); err == nil {
		t.Errorf("QueryBatch against a failing transport returned no error, want one mentioning \"failed: timeout\"")
	} else {
		mcptest.Match(t, "QueryBatch transport error", err.Error(), "failed: timeout")
	}
}

func TestDetectsFormatsByNameAndByContent(t *testing.T) {
	detect := func(filename string, hasFilename bool, content string) string {
		format, _ := DetectFormat(filename, hasFilename, content)
		return format
	}
	mcptest.Equal(t, `DetectFormat("package-lock.json")`, detect("package-lock.json", true, ""), "package-lock")
	mcptest.Equal(t, `DetectFormat("/x/poetry.lock")`, detect("/x/poetry.lock", true, ""), "poetry")
	mcptest.Equal(t, `DetectFormat("go.sum")`, detect("go.sum", true, ""), "go-sum")
	mcptest.Equal(t, `DetectFormat("dev-requirements.txt")`, detect("dev-requirements.txt", true, ""), "requirements")
	mcptest.Equal(t, `DetectFormat(undefined, package-lock content)`, detect("", false, `{"name":"a","lockfileVersion":2}`), "package-lock")
	mcptest.Equal(t, `DetectFormat(undefined, poetry content)`, detect("", false, "[[package]]\nname = \"a\""), "poetry")
	mcptest.Equal(t, `DetectFormat(undefined, go.sum content)`, detect("", false, "golang.org/x/text v0.3.0 h1:abc=\n"), "go-sum")
	mcptest.Equal(t, `DetectFormat(undefined, requirements content)`, detect("", false, "requests==2.0\n"), "requirements")
	mcptest.Equal(t, `DetectFormat(undefined, "hello")`, detect("", false, "hello"), "")
}

func TestPoetryLockAndGoSumParseToExactPins(t *testing.T) {
	poetry, err := ParseLockfile("[[package]]\nname = \"Requests\"\nversion = \"2.31.0\"\n\n[package.extras]\nsocks = []\n\n[[package]]\nname = \"idna\"\nversion = \"3.4\"\n", "poetry")
	if err != nil {
		t.Fatalf("ParseLockfile(poetry) returned error %v, want two packages", err)
	}
	mcptest.Equal(t, "ParseLockfile(poetry) packages", fmt.Sprint(poetry.Packages),
		fmt.Sprint([]LockPackage{{Ecosystem: "PyPI", Name: "requests", Version: "2.31.0"}, {Ecosystem: "PyPI", Name: "idna", Version: "3.4"}}))
	gosum, err := ParseLockfile("golang.org/x/text v0.3.0 h1:a=\ngolang.org/x/text v0.3.0/go.mod h1:b=\nbad line\n", "go-sum")
	if err != nil {
		t.Fatalf("ParseLockfile(go-sum) returned error %v, want one package", err)
	}
	mcptest.Equal(t, "ParseLockfile(go-sum) packages", fmt.Sprint(gosum.Packages),
		fmt.Sprint([]LockPackage{{Ecosystem: "Go", Name: "golang.org/x/text", Version: "0.3.0"}}))
	mcptest.Equal(t, "ParseLockfile(go-sum) skipped", len(gosum.Skipped), 1)
}

func TestPackageLockV1DependenciesTreeIsWalked(t *testing.T) {
	v1, err := ParseLockfile(`{"lockfileVersion":1,"dependencies":{"a":{"version":"1.0.0","dependencies":{"b":{"version":"2.0.0"}}},"c":{"version":"file:../c"}}}`, "package-lock")
	if err != nil {
		t.Fatalf("ParseLockfile(package-lock v1) returned error %v, want two packages", err)
	}
	names := []string{}
	for _, p := range v1.Packages {
		names = append(names, p.Name)
	}
	mcptest.EqualSlice(t, "ParseLockfile(package-lock v1) package names", names, []string{"a", "b"})
	mcptest.Equal(t, "ParseLockfile(package-lock v1) skipped[0].entry", v1.Skipped[0].Entry, "c")
	if _, err := ParseLockfile("{", "package-lock"); err == nil {
		t.Errorf(`ParseLockfile("{") returned no error, want one mentioning "not valid JSON"`)
	} else {
		mcptest.Match(t, `ParseLockfile("{")`, err.Error(), "not valid JSON")
	}
}

func TestStartsOnStdioWhenRunThroughASymlinkedBin(t *testing.T) {
	// An installed bin is a symlink to the executable; the server must still start that way.
	bin, err := filepath.Abs(mcptest.ServerBinary(t, "./cmd/mcp-osv-advisories"))
	if err != nil {
		t.Fatalf("resolving the server binary path failed: %v", err)
	}
	link := filepath.Join(t.TempDir(), "server-bin")
	if err := os.Symlink(bin, link); err != nil {
		t.Fatalf("symlinking %s to %s failed: %v", bin, link, err)
	}
	c := mcptest.ConnectVia(t, link)
	mcptest.Equal(t, "initialize serverInfo.name through a symlink", c.ServerName(), ServerName)
	mcptest.True(t, "tools/list through a symlink returns tools", len(c.ListTools()) > 0)
}
