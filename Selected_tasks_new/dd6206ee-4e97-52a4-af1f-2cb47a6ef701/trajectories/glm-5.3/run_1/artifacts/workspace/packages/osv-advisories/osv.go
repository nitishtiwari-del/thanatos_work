// Package osvadvisories queries OSV.dev for known vulnerabilities.
package osvadvisories

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsurl"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Client constants, matching the original.
const (
	OsvOrigin               = "https://api.osv.dev"
	DefaultTimeoutMs        = 15000
	DefaultMaxResponseBytes = 8 * 1024 * 1024
	BatchChunk              = 100
	MaxBatchQueries         = 1000
)

// Ecosystems names the ecosystems as OSV spells them; input is matched
// case-insensitively and normalised to these.
var Ecosystems = []string{
	"AlmaLinux", "Alpine", "Android", "Bioconductor", "Bitnami", "Chainguard", "ConanCenter", "CRAN", "crates.io", "Debian",
	"GHC", "GitHub Actions", "Go", "Hackage", "Hex", "Linux", "Mageia", "Maven", "npm", "NuGet", "openSUSE", "OSS-Fuzz",
	"Packagist", "Pub", "PyPI", "Red Hat", "Rocky Linux", "RubyGems", "SUSE", "SwiftURL", "Ubuntu", "Wolfi",
}

// NormaliseEcosystem finds the canonical spelling of an ecosystem name.
func NormaliseEcosystem(input string) (string, bool) {
	needle := strings.ToLower(strings.TrimSpace(input))
	for _, ecosystem := range Ecosystems {
		if strings.ToLower(ecosystem) == needle {
			return ecosystem, true
		}
	}
	return "", false
}

// PackageQuery is one package to look up.
type PackageQuery struct {
	Ecosystem string
	Name      string
	Version   string
}

// FetchRequest is what the client asks its fetch to perform.
type FetchRequest struct {
	URL      string
	Method   string
	Headers  map[string]string
	Body     string
	Redirect string
}

// FetchResponse is what a fetch returns.
type FetchResponse struct {
	Status  int
	Headers map[string]string
	Body    io.Reader
}

// FetchFunc performs one HTTP request.
type FetchFunc func(req FetchRequest) (*FetchResponse, error)

// Options configures the client, for tests.
type Options struct {
	Fetch            FetchFunc
	TimeoutMs        int
	MaxResponseBytes int
}

// OsvError is the client's own failure wording.
type OsvError struct{ Message string }

func (e *OsvError) Error() string { return e.Message }

// Client talks to OSV.dev and nothing else.
type Client struct {
	fetch            FetchFunc
	timeoutMs        int
	maxResponseBytes int
}

// NewClient builds a client with the given options.
func NewClient(options Options) *Client {
	fetch := options.Fetch
	if fetch == nil {
		fetch = defaultFetch(options.TimeoutMs)
	}
	timeoutMs := options.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = DefaultTimeoutMs
	}
	maxResponseBytes := options.MaxResponseBytes
	if maxResponseBytes <= 0 {
		maxResponseBytes = DefaultMaxResponseBytes
	}
	return &Client{fetch: fetch, timeoutMs: timeoutMs, maxResponseBytes: maxResponseBytes}
}

// defaultFetch performs the request with net/http, refusing redirects.
func defaultFetch(timeoutMs int) FetchFunc {
	return func(req FetchRequest) (*FetchResponse, error) {
		if timeoutMs <= 0 {
			timeoutMs = DefaultTimeoutMs
		}
		method := req.Method
		var body io.Reader
		if req.Body != "" {
			body = strings.NewReader(req.Body)
		}
		request, err := http.NewRequest(method, req.URL, body)
		if err != nil {
			return nil, err
		}
		for name, value := range req.Headers {
			request.Header.Set(name, value)
		}
		client := &http.Client{
			Timeout: time.Duration(timeoutMs) * time.Millisecond,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return errors.New("redirect mode is set to error")
			},
		}
		res, err := client.Do(request)
		if err != nil {
			if res != nil {
				_ = res.Body.Close()
			}
			return nil, errors.New("fetch failed")
		}
		headers := map[string]string{}
		for name, values := range res.Header {
			if len(values) > 0 {
				headers[strings.ToLower(name)] = values[0]
			}
		}
		return &FetchResponse{Status: res.StatusCode, Headers: headers, Body: res.Body}, nil
	}
}

// request performs one OSV request, with the response size capped.
func (c *Client) request(path string, body jsval.Value) (jsval.Value, error) {
	url, err := jsurl.ParseURL(OsvOrigin + path)
	if err != nil {
		return nil, &OsvError{Message: "invalid OSV url"}
	}
	if url.Origin() != OsvOrigin {
		return nil, &OsvError{Message: fmt.Sprintf("refusing to contact %s; only %s is allowed", url.Origin(), OsvOrigin)}
	}
	method := "GET"
	headers := map[string]string{"accept": "application/json"}
	requestBody := ""
	if body != nil {
		method = "POST"
		headers["content-type"] = "application/json"
		requestBody = jsval.MustStringify(body, 0)
	}
	res, err := c.fetch(FetchRequest{
		URL:      url.String(),
		Method:   method,
		Headers:  headers,
		Body:     requestBody,
		Redirect: "error",
	})
	if err != nil {
		return nil, &OsvError{Message: fmt.Sprintf("request to %s failed: %s", url.Path, err.Error())}
	}
	if res.Status == 404 {
		if res.Body != nil {
			if closer, ok := res.Body.(io.Closer); ok {
				_ = closer.Close()
			}
		}
		return nil, nil
	}
	if res.Status < 200 || res.Status >= 300 {
		if res.Body != nil {
			if closer, ok := res.Body.(io.Closer); ok {
				_ = closer.Close()
			}
		}
		return nil, &OsvError{Message: fmt.Sprintf("OSV responded %d for %s", res.Status, url.Path)}
	}
	text, err := c.readBounded(res, c.maxResponseBytes)
	if err != nil {
		return nil, err
	}
	value, parseErr := jsval.Parse(text)
	if parseErr != nil {
		return nil, &OsvError{Message: fmt.Sprintf("OSV returned a non-JSON body for %s", url.Path)}
	}
	return value, nil
}

// readBounded reads the body, refusing more than maxBytes.
func (c *Client) readBounded(res *FetchResponse, maxBytes int) (string, error) {
	if declared, ok := res.Headers["content-length"]; ok {
		if n, err := strconv.Atoi(declared); err == nil && n > maxBytes {
			return "", &OsvError{Message: fmt.Sprintf("response of %d bytes exceeds the %d byte limit", n, maxBytes)}
		}
	}
	if res.Body == nil {
		return "", nil
	}
	var chunks []byte
	total := 0
	buffer := make([]byte, 32*1024)
	for {
		n, err := res.Body.Read(buffer)
		total += n
		if total > maxBytes {
			if closer, ok := res.Body.(io.Closer); ok {
				_ = closer.Close()
			}
			return "", &OsvError{Message: fmt.Sprintf("response exceeds the %d byte limit", maxBytes)}
		}
		chunks = append(chunks, buffer[:n]...)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", &OsvError{Message: fmt.Sprintf("reading the OSV response failed: %s", err.Error())}
		}
	}
	return string(chunks), nil
}

// QueryPackage posts /v1/query, following the page token for up to five pages.
func (c *Client) QueryPackage(query PackageQuery) ([]jsval.Value, error) {
	vulns := []jsval.Value{}
	pageToken := ""
	for page := 0; page < 5; page++ {
		packageObj := jsval.NewObj()
		packageObj.Set("name", query.Name)
		packageObj.Set("ecosystem", query.Ecosystem)
		payload := jsval.NewObj()
		payload.Set("package", packageObj)
		if query.Version != "" {
			payload.Set("version", query.Version)
		}
		if pageToken != "" {
			payload.Set("page_token", pageToken)
		}
		data, err := c.request("/v1/query", payload)
		if err != nil {
			return nil, err
		}
		if data == nil {
			break
		}
		if obj, ok := data.(*jsval.Obj); ok {
			if raw, present := obj.Get("vulns"); present {
				if arr, isArr := raw.(*jsval.Arr); isArr {
					vulns = append(vulns, arr.Items...)
				}
			}
			next, _ := obj.GetString("next_page_token")
			if next == "" {
				break
			}
			pageToken = next
			continue
		}
		break
	}
	return vulns, nil
}

// QueryBatch posts /v1/querybatch in chunks, returning the vulnerability ids
// per query, in the same order.
func (c *Client) QueryBatch(queries []PackageQuery) ([][]string, error) {
	if len(queries) > MaxBatchQueries {
		return nil, &OsvError{Message: fmt.Sprintf("at most %d packages per batch", MaxBatchQueries)}
	}
	out := [][]string{}
	for i := 0; i < len(queries); i += BatchChunk {
		end := i + BatchChunk
		if end > len(queries) {
			end = len(queries)
		}
		chunk := queries[i:end]
		queryArray := &jsval.Arr{}
		for _, query := range chunk {
			packageObj := jsval.NewObj()
			packageObj.Set("name", query.Name)
			packageObj.Set("ecosystem", query.Ecosystem)
			entry := jsval.NewObj()
			entry.Set("package", packageObj)
			if query.Version != "" {
				entry.Set("version", query.Version)
			}
			queryArray.Append(entry)
		}
		payload := jsval.NewObj()
		payload.Set("queries", queryArray)
		data, err := c.request("/v1/querybatch", payload)
		if err != nil {
			return nil, err
		}
		var results []*jsval.Obj
		if obj, ok := data.(*jsval.Obj); ok {
			if raw, present := obj.Get("results"); present {
				if arr, isArr := raw.(*jsval.Arr); isArr {
					for _, item := range arr.Items {
						if entry, isObj := item.(*jsval.Obj); isObj {
							results = append(results, entry)
						} else {
							results = append(results, nil)
						}
					}
				}
			}
		}
		for j := 0; j < len(chunk); j++ {
			ids := []string{}
			if j < len(results) && results[j] != nil {
				if raw, present := results[j].Get("vulns"); present {
					if arr, isArr := raw.(*jsval.Arr); isArr {
						for _, item := range arr.Items {
							if entry, isObj := item.(*jsval.Obj); isObj {
								if id, ok := entry.GetString("id"); ok {
									ids = append(ids, id)
								}
							}
						}
					}
				}
			}
			out = append(out, ids)
		}
	}
	return out, nil
}

// GetVulnerability fetches one advisory, nil when OSV does not know the id.
func (c *Client) GetVulnerability(id string) (jsval.Value, error) {
	return c.request("/v1/vulns/"+urlEncode(id), nil)
}

// urlEncode escapes a path segment the way encodeURIComponent does.
func urlEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '-' || c == '_' || c == '.' || c == '!' || c == '~' || c == '*' || c == '\'' || c == '(' || c == ')':
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0x0f])
		}
	}
	return b.String()
}

// Summarise renders an OSV record the way the original's summarise does,
// keeping the original's key order and omitting absent optional fields.
func Summarise(v *jsval.Obj) *jsval.Obj {
	out := jsval.NewObj()
	id, _ := v.GetString("id")
	out.Set("id", id)

	aliases := &jsval.Arr{}
	if raw, present := v.Get("aliases"); present {
		if arr, ok := raw.(*jsval.Arr); ok {
			aliases = arr
		}
	}
	out.Set("aliases", aliases)

	summary, hasSummary := v.GetString("summary")
	if !hasSummary {
		if raw, present := v.Get("details"); present {
			if details, ok := raw.(string); ok {
				summary = jsSubstr(details, 0, 300)
			}
		}
	}
	out.Set("summary", summary)

	severity := &jsval.Arr{}
	if raw, present := v.Get("severity"); present {
		if arr, ok := raw.(*jsval.Arr); ok {
			for _, item := range arr.Items {
				if entry, isObj := item.(*jsval.Obj); isObj {
					scoreType, _ := entry.GetString("type")
					score, _ := entry.GetString("score")
					severity.Append(scoreType + ": " + score)
				}
			}
		}
	}
	if raw, present := v.Get("database_specific"); present {
		if entry, isObj := raw.(*jsval.Obj); isObj {
			if severityValue, has := entry.Get("severity"); has {
				if text, isStr := severityValue.(string); isStr {
					severity.Append("database: " + text)
				}
			}
		}
	}
	out.Set("severity", severity)

	for _, key := range []string{"published", "modified", "withdrawn"} {
		if value, present := v.Get(key); present {
			out.Set(key, value)
		}
	}

	ranges := &jsval.Arr{}
	fixed := []string{}
	seenFixed := map[string]bool{}
	if raw, present := v.Get("affected"); present {
		if arr, ok := raw.(*jsval.Arr); ok {
			for _, affectedRaw := range arr.Items {
				affected, isObj := affectedRaw.(*jsval.Obj)
				if !isObj {
					continue
				}
				packageName, ecosystem := "", ""
				if packageRaw, has := affected.Get("package"); has {
					if packageObj, isObj := packageRaw.(*jsval.Obj); isObj {
						packageName, _ = packageObj.GetString("name")
						ecosystem, _ = packageObj.GetString("ecosystem")
					}
				}
				if rangesRaw, has := affected.Get("ranges"); has {
					if rangesArr, isArr := rangesRaw.(*jsval.Arr); isArr {
						for _, rangeRaw := range rangesArr.Items {
							rangeObj, isObj := rangeRaw.(*jsval.Obj)
							if !isObj {
								continue
							}
							entry := jsval.NewObj()
							entry.Set("package", packageName)
							entry.Set("ecosystem", ecosystem)
							if eventsRaw, has := rangeObj.Get("events"); has {
								if events, isArr := eventsRaw.(*jsval.Arr); isArr {
									for _, eventRaw := range events.Items {
										event, isObj := eventRaw.(*jsval.Obj)
										if !isObj {
											continue
										}
										if introduced, present := event.Get("introduced"); present {
											entry.Set("introduced", introduced)
										}
										if fixedValue, present := event.Get("fixed"); present {
											entry.Set("fixed", fixedValue)
											if text, isStr := fixedValue.(string); isStr && !seenFixed[text] {
												seenFixed[text] = true
												fixed = append(fixed, text)
											}
										}
										if lastAffected, present := event.Get("last_affected"); present {
											entry.Set("last_affected", lastAffected)
										}
									}
								}
							}
							ranges.Append(entry)
						}
					}
				}
			}
		}
	}
	out.Set("affected_ranges", ranges)

	fixedArray := &jsval.Arr{}
	for _, version := range fixed {
		fixedArray.Append(version)
	}
	out.Set("fixed_versions", fixedArray)

	references := &jsval.Arr{}
	if raw, present := v.Get("references"); present {
		if arr, ok := raw.(*jsval.Arr); ok {
			for i, item := range arr.Items {
				if i >= 8 {
					break
				}
				if entry, isObj := item.(*jsval.Obj); isObj {
					if url, has := entry.GetString("url"); has {
						references.Append(url)
					}
				}
			}
		}
	}
	out.Set("references", references)
	return out
}

// jsSubstr slices by UTF-16 code units, the way String.prototype.slice does.
func jsSubstr(s string, start, end int) string {
	units := jsval.UTF16Of(s)
	if start < 0 {
		start = 0
	}
	if end > len(units) {
		end = len(units)
	}
	if start >= end {
		return ""
	}
	return jsval.U16ToUTF8(units[start:end])
}
