package osvadvisories

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Defaults of the OSV client.
const (
	OsvOrigin               = "https://api.osv.dev"
	DefaultTimeout          = 15 * time.Second
	DefaultMaxResponseBytes = 8 * 1024 * 1024
	BatchChunk              = 100
	MaxBatchQueries         = 1000
)

// Ecosystems are the ecosystem names as OSV spells them. Input is matched
// case-insensitively and normalised to these.
var Ecosystems = []string{
	"AlmaLinux", "Alpine", "Android", "Bioconductor", "Bitnami", "Chainguard", "ConanCenter", "CRAN", "crates.io", "Debian",
	"GHC", "GitHub Actions", "Go", "Hackage", "Hex", "Linux", "Mageia", "Maven", "npm", "NuGet", "openSUSE", "OSS-Fuzz",
	"Packagist", "Pub", "PyPI", "Red Hat", "Rocky Linux", "RubyGems", "SUSE", "SwiftURL", "Ubuntu", "Wolfi",
}

// NormaliseEcosystem maps caller input onto an OSV ecosystem name.
func NormaliseEcosystem(input string) (string, bool) {
	needle := strings.ToLower(strings.TrimSpace(input))
	for _, e := range Ecosystems {
		if strings.ToLower(e) == needle {
			return e, true
		}
	}
	return "", false
}

// Error is a failure of an OSV request.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

func osvErrorf(format string, args ...any) error {
	return &Error{Message: fmt.Sprintf(format, args...)}
}

// Request is one HTTP request the client wants to make.
type Request struct {
	Method string
	URL    string
	Body   []byte
}

// Response is the part of an HTTP response the client reads.
type Response struct {
	Status        int
	ContentLength int
	Body          []byte
}

// Fetcher performs an HTTP request. Tests substitute a double for it.
type Fetcher func(Request) (*Response, error)

// Client talks to api.osv.dev and nothing else.
type Client struct {
	Fetch            Fetcher
	Timeout          time.Duration
	MaxResponseBytes int
}

// NewClient returns a client that makes real HTTPS requests.
func NewClient() *Client {
	return &Client{Timeout: DefaultTimeout, MaxResponseBytes: DefaultMaxResponseBytes}
}

func (c *Client) maxBytes() int {
	if c.MaxResponseBytes > 0 {
		return c.MaxResponseBytes
	}
	return DefaultMaxResponseBytes
}

func (c *Client) timeout() time.Duration {
	if c.Timeout > 0 {
		return c.Timeout
	}
	return DefaultTimeout
}

// httpFetch performs the request over HTTPS, refusing redirects and body downloads
// beyond the cap.
func (c *Client) httpFetch(req Request) (*Response, error) {
	client := &http.Client{
		Timeout: c.timeout(),
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("redirects are not followed")
		},
	}
	var body io.Reader
	if req.Body != nil {
		body = strings.NewReader(string(req.Body))
	}
	httpReq, err := http.NewRequest(req.Method, req.URL, body)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("accept", "application/json")
	if req.Body != nil {
		httpReq.Header.Set("content-type", "application/json")
	}
	res, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = res.Body.Close()
	}()
	declared := -1
	if value := res.Header.Get("content-length"); value != "" {
		if n, convErr := strconv.Atoi(value); convErr == nil {
			declared = n
		}
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, int64(c.maxBytes())+1))
	if err != nil {
		return nil, err
	}
	return &Response{Status: res.StatusCode, ContentLength: declared, Body: data}, nil
}

// request performs one OSV call and parses the JSON body. A 404 yields an undefined value.
func (c *Client) request(path string, body jsval.Value) (jsval.Value, error) {
	target, err := url.Parse(OsvOrigin + path)
	if err != nil {
		return jsval.Undef(), osvErrorf("refusing to contact %s; only %s is allowed", path, OsvOrigin)
	}
	if origin := target.Scheme + "://" + target.Host; origin != OsvOrigin {
		return jsval.Undef(), osvErrorf("refusing to contact %s; only %s is allowed", origin, OsvOrigin)
	}
	req := Request{Method: "GET", URL: target.String()}
	if !body.IsUndefined() {
		req.Method = "POST"
		req.Body = []byte(body.Stringify(0))
	}
	fetch := c.Fetch
	if fetch == nil {
		fetch = c.httpFetch
	}
	res, err := fetch(req)
	if err != nil {
		return jsval.Undef(), osvErrorf("request to %s failed: %s", target.Path, err)
	}
	if res.Status == 404 {
		return jsval.NullValue(), nil
	}
	if res.Status < 200 || res.Status > 299 {
		return jsval.Undef(), osvErrorf("OSV responded %d for %s", res.Status, target.Path)
	}
	if res.ContentLength > c.maxBytes() {
		return jsval.Undef(), osvErrorf("response of %d bytes exceeds the %d byte limit", res.ContentLength, c.maxBytes())
	}
	if len(res.Body) > c.maxBytes() {
		return jsval.Undef(), osvErrorf("response exceeds the %d byte limit", c.maxBytes())
	}
	parsed, parseErr := jsval.Parse(string(res.Body))
	if parseErr != nil {
		return jsval.Undef(), osvErrorf("OSV returned a non-JSON body for %s", target.Path)
	}
	return parsed, nil
}

// PackageQuery is one package to look up.
type PackageQuery struct {
	Ecosystem string
	Name      string
	Version   string
}

func (q PackageQuery) payload(pageToken string) jsval.Value {
	o := jsval.NewObj()
	o.Set("package", jsval.O(
		jsval.P("name", jsval.S(q.Name)),
		jsval.P("ecosystem", jsval.S(q.Ecosystem)),
	))
	if q.Version != "" {
		o.Set("version", jsval.S(q.Version))
	}
	if pageToken != "" {
		o.Set("page_token", jsval.S(pageToken))
	}
	return o.Value()
}

// QueryPackage posts to /v1/query, following next_page_token for up to five pages.
func (c *Client) QueryPackage(q PackageQuery) ([]jsval.Value, error) {
	vulns := []jsval.Value{}
	pageToken := ""
	for page := 0; page < 5; page++ {
		data, err := c.request("/v1/query", q.payload(pageToken))
		if err != nil {
			return nil, err
		}
		if data.IsNull() || data.IsUndefined() {
			break
		}
		vulns = append(vulns, data.Get("vulns").Items()...)
		if !data.Get("next_page_token").IsString() || data.Get("next_page_token").Str() == "" {
			break
		}
		pageToken = data.Get("next_page_token").Str()
	}
	return vulns, nil
}

// QueryBatch posts to /v1/querybatch in chunks and returns the ids per query, in order.
func (c *Client) QueryBatch(queries []PackageQuery) ([][]string, error) {
	if len(queries) > MaxBatchQueries {
		return nil, osvErrorf("at most %d packages per batch", MaxBatchQueries)
	}
	out := [][]string{}
	for i := 0; i < len(queries); i += BatchChunk {
		end := i + BatchChunk
		if end > len(queries) {
			end = len(queries)
		}
		chunk := queries[i:end]
		items := make([]jsval.Value, 0, len(chunk))
		for _, q := range chunk {
			entry := jsval.NewObj()
			entry.Set("package", jsval.O(
				jsval.P("name", jsval.S(q.Name)),
				jsval.P("ecosystem", jsval.S(q.Ecosystem)),
			))
			if q.Version != "" {
				entry.Set("version", jsval.S(q.Version))
			}
			items = append(items, entry.Value())
		}
		data, err := c.request("/v1/querybatch", jsval.O(jsval.P("queries", jsval.A(items...))))
		if err != nil {
			return nil, err
		}
		results := data.Get("results")
		for j := range chunk {
			ids := []string{}
			if j < len(results.Items()) {
				for _, v := range results.Items()[j].Get("vulns").Items() {
					ids = append(ids, v.Get("id").Str())
				}
			}
			out = append(out, ids)
		}
	}
	return out, nil
}

// GetVulnerability fetches one advisory. The second result is false when OSV does not know it.
func (c *Client) GetVulnerability(id string) (jsval.Value, bool, error) {
	data, err := c.request("/v1/vulns/"+url.PathEscape(id), jsval.Undef())
	if err != nil {
		return jsval.Undef(), false, err
	}
	if data.IsNull() || data.IsUndefined() {
		return jsval.Undef(), false, nil
	}
	return data, true, nil
}

// Summarise reduces an OSV record to the fields the tools report.
func Summarise(v jsval.Value) jsval.Value {
	severity := []jsval.Value{}
	for _, s := range v.Get("severity").Items() {
		severity = append(severity, jsval.S(fmt.Sprintf("%s: %s", stringOf(s.Get("type")), stringOf(s.Get("score")))))
	}
	if dbSeverity := v.Get("database_specific").Get("severity"); dbSeverity.IsString() {
		severity = append(severity, jsval.S("database: "+dbSeverity.Str()))
	}
	ranges := []jsval.Value{}
	fixed := []string{}
	seenFixed := map[string]bool{}
	for _, a := range v.Get("affected").Items() {
		for _, r := range a.Get("ranges").Items() {
			entry := jsval.NewObj()
			name := ""
			ecosystem := ""
			if a.Get("package").IsObject() {
				name = a.Get("package").Get("name").Str()
				ecosystem = a.Get("package").Get("ecosystem").Str()
			}
			entry.Set("package", jsval.S(name))
			entry.Set("ecosystem", jsval.S(ecosystem))
			for _, e := range r.Get("events").Items() {
				if !e.Get("introduced").IsUndefined() {
					entry.Set("introduced", e.Get("introduced"))
				}
				if !e.Get("fixed").IsUndefined() {
					entry.Set("fixed", e.Get("fixed"))
					value := stringOf(e.Get("fixed"))
					if !seenFixed[value] {
						seenFixed[value] = true
						fixed = append(fixed, value)
					}
				}
				if !e.Get("last_affected").IsUndefined() {
					entry.Set("last_affected", e.Get("last_affected"))
				}
			}
			ranges = append(ranges, entry.Value())
		}
	}
	summary := v.Get("summary")
	if summary.IsUndefined() || summary.IsNull() {
		if details := v.Get("details"); truthy(details) {
			runes := []rune(stringOf(details))
			if len(runes) > 300 {
				summary = jsval.S(string(runes[:300]))
			} else {
				summary = details
			}
		} else {
			summary = jsval.S("")
		}
	}
	aliases := v.Get("aliases")
	if aliases.IsUndefined() || aliases.IsNull() {
		aliases = jsval.A()
	}
	references := []jsval.Value{}
	for i, r := range v.Get("references").Items() {
		if i >= 8 {
			break
		}
		references = append(references, r.Get("url"))
	}
	return jsval.O(
		jsval.P("id", v.Get("id")),
		jsval.P("aliases", aliases),
		jsval.P("summary", summary),
		jsval.P("severity", jsval.A(severity...)),
		jsval.P("published", v.Get("published")),
		jsval.P("modified", v.Get("modified")),
		jsval.P("withdrawn", v.Get("withdrawn")),
		jsval.P("affected_ranges", jsval.A(ranges...)),
		jsval.P("fixed_versions", jsval.Strings(fixed)),
		jsval.P("references", jsval.A(references...)),
	)
}
