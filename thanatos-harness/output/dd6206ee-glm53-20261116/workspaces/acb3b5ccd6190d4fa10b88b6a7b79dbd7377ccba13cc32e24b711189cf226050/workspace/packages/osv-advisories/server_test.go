package osvadvisories

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/basitalisandhu/dev-mcp-servers/internal/mcptest"
)

// ghsa is the advisory the fake OSV returns, as the upstream fixture spells it.
const ghsa = `{"id":"GHSA-test-0001","summary":"Prototype pollution in example","aliases":["CVE-2020-0001"],"published":"2020-01-01T00:00:00Z","modified":"2021-01-01T00:00:00Z","severity":[{"type":"CVSS_V3","score":"CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:H/I:H/A:H"}],"affected":[{"package":{"ecosystem":"npm","name":"example"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"1.2.3"}]}]}],"references":[{"type":"ADVISORY","url":"https://example.com/advisory"}],"database_specific":{"severity":"HIGH"}}`

// fetchCall records one request the fake fetch saw.
type fetchCall struct {
	URL      string
	Method   string
	Body     map[string]any
	Redirect string
}

// osErr is the error the fake fetch throws.
type osErr string

func (e osErr) Error() string { return string(e) }

// fakeFetch answers api.osv.dev the way the upstream double does.
func fakeFetch(calls *[]fetchCall) FetchFunc {
	return func(req FetchRequest) (*FetchResponse, error) {
		var body map[string]any
		if req.Body != "" {
			if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
				return nil, err
			}
		}
		*calls = append(*calls, fetchCall{URL: req.URL, Method: req.Method, Body: body, Redirect: req.Redirect})
		if !strings.HasPrefix(req.URL, "https://api.osv.dev/") {
			return nil, osErr("wrong origin")
		}
		path := strings.TrimPrefix(req.URL, "https://api.osv.dev")
		status := 200
		var text string
		switch {
		case path == "/v1/query":
			if body["package"].(map[string]any)["name"] == "example" {
				text = `{"vulns":[` + ghsa + `]}`
			} else {
				text = `{}`
			}
		case path == "/v1/querybatch":
			var rows []string
			for _, q := range body["queries"].([]any) {
				name := q.(map[string]any)["package"].(map[string]any)["name"]
				if name == "example" || name == "lodash" {
					rows = append(rows, `{"vulns":[{"id":"GHSA-test-0001","modified":"x"}]}`)
				} else {
					rows = append(rows, `{}`)
				}
			}
			text = `{"results":[` + strings.Join(rows, ",") + `]}`
		case path == "/v1/vulns/GHSA-test-0001":
			text = ghsa
		case strings.HasPrefix(path, "/v1/vulns/"):
			status = 404
			text = "not found"
		default:
			status = 500
			text = "boom"
		}
		return &FetchResponse{
			Status:  status,
			Headers: map[string]string{"content-type": "application/json"},
			Body:    strings.NewReader(text),
		}, nil
	}
}

func connected(t *testing.T, calls *[]fetchCall) (*mcptest.Conn, func()) {
	t.Helper()
	server := NewServerWithOptions(Options{Fetch: fakeFetch(calls)})
	c := mcptest.New(t, server)
	return c, func() { c.Close() }
}

// parse decodes a tool result's JSON text.
func parse(t *testing.T, r mcptest.CallResult) map[string]any {
	t.Helper()
	out := map[string]any{}
	if err := json.Unmarshal([]byte(r.Text), &out); err != nil {
		t.Fatalf("parsing tool result %q: %v", r.Text, err)
	}
	return out
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// TestExposesTheFourDocumentedToolsAllReadOnly ports
// "exposes the four documented tools, all read-only".
func TestExposesTheFourDocumentedToolsAllReadOnly(t *testing.T) {
	if mcptest.ServerBin() != "" {
		t.Skip("the fake fetch needs the in-process server")
	}
	calls := []fetchCall{}
	client, closeClient := connected(t, &calls)
	defer closeClient()
	tools := client.ListTools()
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	sortStrings(names)
	want := []string{"get_vulnerability", "query_batch", "query_package", "scan_lockfile"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("listTools names: got %v, want %v", names, want)
		}
	}
	for name, readOnly := range client.ListToolAnnotations(t) {
		if !readOnly {
			t.Fatalf("tool %s readOnlyHint: got false, want true", name)
		}
	}
	if name, _ := client.Initialize()["name"].(string); name != ServerName {
		t.Fatalf("serverInfo.name: got %q, want %q", name, ServerName)
	}
}
