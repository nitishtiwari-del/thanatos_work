// Package securityheaders fetches a URL's response headers and grades them.
package securityheaders

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsurl"
)

// Defaults and limits, matching the original.
const (
	DefaultTimeoutMs    = 10000
	DefaultMaxRedirects = 5
	MaxRedirects        = 10

	userAgent = "mcp-security-headers/0.1 (+https://github.com/basitalisandhu/dev-mcp-servers)"
)

// FetchResponse is what a FetchFunc returns: the status, every header and a
// body the caller closes without reading.
type FetchResponse struct {
	Status  int
	Headers map[string][]string
	Body    io.Closer
}

// FetchFunc performs one HTTP request, following no redirects itself.
type FetchFunc func(rawURL string, method string) (*FetchResponse, error)

// ResolveFunc resolves a hostname to its addresses.
type ResolveFunc func(hostname string) ([]string, error)

// Options injects the fetch and resolver, for tests.
type Options struct {
	Fetch        FetchFunc
	Resolve      ResolveFunc
	TimeoutMs    int
	MaxRedirects int
}

// FetchedHeaders is the shape the check_url_headers tool returns.
type FetchedHeaders struct {
	RequestedURL string
	FinalURL     string
	Method       string
	Status       int
	Redirects    []Redirect
	Headers      map[string]string
	SetCookie    []string
}

// Redirect is one hop of the redirect chain.
type Redirect struct {
	From   string
	To     string
	Status int
}

// UnsafeUrlError is the refusal the original words for private targets.
type UnsafeUrlError struct{ Message string }

func (e *UnsafeUrlError) Error() string { return e.Message }

// io is imported here to keep the fetcher's surface small for its callers.
type closer = interface {
	Close() error
}

// defaultFetch performs the request with net/http, manual redirects and the
// caller's timeout.
func defaultFetch(timeoutMs int) FetchFunc {
	return func(rawURL string, method string) (*FetchResponse, error) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMs)*time.Millisecond)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, method, rawURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("user-agent", userAgent)
		req.Header.Set("accept", "*/*")
		client := &http.Client{
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		res, err := client.Do(req)
		if err != nil {
			// Node's fetch words a transport failure as "fetch failed" and a
			// timeout as the AbortSignal's message.
			if ctx.Err() == context.DeadlineExceeded {
				return nil, errors.New("The operation was aborted due to timeout")
			}
			return nil, errors.New("fetch failed")
		}
		headers := map[string][]string{}
		for name, values := range res.Header {
			headers[strings.ToLower(name)] = values
		}
		return &FetchResponse{Status: res.StatusCode, Headers: headers, Body: res.Body}, nil
	}
}

// defaultResolve resolves a hostname the way node's dns.lookup does, wording
// its errors the way getaddrinfo does.
func defaultResolve(hostname string) ([]string, error) {
	ips, err := net.LookupIP(hostname)
	if err != nil {
		return nil, fmt.Errorf("getaddrinfo %s %s", dnsErrCode(err), hostname)
	}
	out := make([]string, 0, len(ips))
	for _, ip := range ips {
		out = append(out, ip.String())
	}
	return out, nil
}

// dnsErrCode picks the getaddrinfo code node's errors carry.
func dnsErrCode(err error) string {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		if dnsErr.IsNotFound {
			return "ENOTFOUND"
		}
	}
	return "EAI_AGAIN"
}

func ipv4ToInt(ip string) (uint32, error) {
	parts := strings.Split(ip, ".")
	if len(parts) != 4 {
		return 0, errors.New("not an IPv4 address")
	}
	var n uint32
	for _, part := range parts {
		if part == "" || len(part) > 3 {
			return 0, errors.New("not an IPv4 address")
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return 0, errors.New("not an IPv4 address")
			}
		}
		octet := 0
		for _, c := range part {
			octet = octet*10 + int(c-'0')
		}
		n = (n << 8) + uint32(octet)
	}
	return n, nil
}

// v4Blocked lists the IPv4 ranges the fetcher refuses.
var v4Blocked = []struct {
	base string
	bits int
}{
	{"0.0.0.0", 8}, {"10.0.0.0", 8}, {"100.64.0.0", 10}, {"127.0.0.0", 8},
	{"169.254.0.0", 16}, {"172.16.0.0", 12}, {"192.0.0.0", 24}, {"192.168.0.0", 16},
	{"198.18.0.0", 15}, {"224.0.0.0", 4}, {"240.0.0.0", 4},
}

// IsPrivateIPv4 reports whether ip is in a range the fetcher refuses.
func IsPrivateIPv4(ip string) bool {
	n, err := ipv4ToInt(ip)
	if err != nil {
		return true
	}
	for _, block := range v4Blocked {
		base, err := ipv4ToInt(block.base)
		if err != nil {
			continue
		}
		if block.bits == 0 || n>>(32-block.bits) == base>>(32-block.bits) {
			return true
		}
	}
	return false
}

// IsPrivateIPv6 reports whether ip is in a range the fetcher refuses.
func IsPrivateIPv6(ip string) bool {
	lower := strings.ToLower(ip)
	lower = strings.TrimPrefix(lower, "[")
	lower = strings.TrimSuffix(lower, "]")
	if lower == "::" || lower == "::1" {
		return true
	}
	if mapped := jsMappedV4(lower); mapped != "" {
		return IsPrivateIPv4(mapped)
	}
	first := strings.SplitN(lower, ":", 2)[0]
	if len(first) >= 2 && first[0] == 'f' && (first[1] == 'e' && strings.ContainsAny(first[2:3], "89ab")) {
		return true
	}
	if strings.HasPrefix(first, "fe8") || strings.HasPrefix(first, "fe9") ||
		strings.HasPrefix(first, "fea") || strings.HasPrefix(first, "feb") {
		return true
	}
	if strings.HasPrefix(first, "fc") || strings.HasPrefix(first, "fd") {
		return true
	}
	if first == "" || first == "0" {
		return true
	}
	if strings.HasPrefix(first, "ff") {
		return true
	}
	return false
}

// jsMappedV4 extracts the IPv4 tail of a ::ffff:a.b.c.d address.
func jsMappedV4(lower string) string {
	if !strings.HasPrefix(lower, "::ffff:") {
		return ""
	}
	tail := strings.TrimPrefix(lower, "::ffff:")
	parts := strings.Split(tail, ".")
	if len(parts) != 4 {
		return ""
	}
	for _, part := range parts {
		if part == "" {
			return ""
		}
		for _, c := range part {
			if c < '0' || c > '9' {
				return ""
			}
		}
	}
	return tail
}

// IPKind mirrors node's isIP: 4 for IPv4, 6 for IPv6, 0 otherwise.
func IPKind(ip string) int {
	if strings.Contains(ip, ":") {
		if net.ParseIP(ip) != nil {
			return 6
		}
		return 0
	}
	if n, err := ipv4ToInt(ip); err == nil {
		_ = n
		// net.ParseIP accepts the forms node's isIP accepts for IPv4.
		if net.ParseIP(ip) != nil && net.ParseIP(ip).To4() != nil {
			return 4
		}
	}
	return 0
}

// IsPrivateAddress reports whether a literal IP is refused.
func IsPrivateAddress(ip string) bool {
	switch IPKind(ip) {
	case 4:
		return IsPrivateIPv4(ip)
	case 6:
		return IsPrivateIPv6(ip)
	}
	return true
}

// IsBlockedHostname reports whether a hostname is local by name alone.
func IsBlockedHostname(hostname string) bool {
	h := strings.ToLower(hostname)
	h = strings.TrimSuffix(h, ".")
	return h == "localhost" || strings.HasSuffix(h, ".localhost") ||
		strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") ||
		h == "metadata.google.internal"
}

// AssertPublicUrl validates a URL the way the original does, resolving the
// host through resolve.
func AssertPublicUrl(raw string, resolve ResolveFunc) (*jsurl.URL, error) {
	url, err := jsurl.ParseURL(raw)
	if err != nil {
		return nil, &UnsafeUrlError{Message: jsQuote(raw) + " is not an absolute URL"}
	}
	if url.Protocol() != "http:" && url.Protocol() != "https:" {
		return nil, &UnsafeUrlError{Message: "only http and https URLs are supported, not " + url.Protocol()}
	}
	if url.Username != "" || url.Password != "" {
		return nil, &UnsafeUrlError{Message: "URLs with embedded credentials are refused"}
	}
	host := strings.TrimPrefix(strings.TrimSuffix(url.Host, "]"), "[")
	if IsBlockedHostname(host) {
		return nil, &UnsafeUrlError{Message: host + " is a local hostname; only public hosts are fetched"}
	}
	if IPKind(host) != 0 {
		if IsPrivateAddress(host) {
			return nil, &UnsafeUrlError{Message: host + " is a private, loopback, link-local or reserved address"}
		}
		return url, nil
	}
	addresses, err := resolve(host)
	if err != nil {
		return nil, &UnsafeUrlError{Message: host + " does not resolve: " + err.Error()}
	}
	if len(addresses) == 0 {
		return nil, &UnsafeUrlError{Message: host + " does not resolve to any address"}
	}
	for _, address := range addresses {
		if IsPrivateAddress(address) {
			return nil, &UnsafeUrlError{Message: host + " resolves to " + address + ", a private or reserved address; refusing to fetch"}
		}
	}
	return url, nil
}

// FetchHeaders fetches the response headers for a public URL, following a
// limited number of redirects, each re-checked.
func FetchHeaders(raw, method string, options Options) (*FetchedHeaders, error) {
	fetch := options.Fetch
	resolve := options.Resolve
	if resolve == nil {
		resolve = defaultResolve
	}
	timeoutMs := options.TimeoutMs
	if timeoutMs <= 0 {
		timeoutMs = DefaultTimeoutMs
	}
	if fetch == nil {
		fetch = defaultFetch(timeoutMs)
	}
	maxRedirects := options.MaxRedirects
	if maxRedirects <= 0 {
		maxRedirects = DefaultMaxRedirects
	}
	if maxRedirects > MaxRedirects {
		maxRedirects = MaxRedirects
	}
	redirects := []Redirect{}
	current, err := AssertPublicUrl(raw, resolve)
	if err != nil {
		return nil, err
	}
	currentMethod := method
	for hop := 0; ; hop++ {
		res, err := fetch(current.String(), currentMethod)
		if err != nil {
			return nil, fmt.Errorf("request to %s failed: %s", current.Origin(), err.Error())
		}
		if res.Body != nil {
			_ = res.Body.Close()
		}
		if currentMethod == "HEAD" && (res.Status == 405 || res.Status == 501) {
			currentMethod = "GET"
			continue
		}
		location := headerGet(res.Headers, "location")
		if res.Status >= 300 && res.Status < 400 && location != "" {
			if hop >= maxRedirects {
				return nil, fmt.Errorf("more than %d redirects (last: %s -> %s)", maxRedirects, current.String(), location)
			}
			next, err := jsurl.Parse(location, current)
			if err != nil {
				return nil, err
			}
			checked, err := AssertPublicUrl(next.String(), resolve)
			if err != nil {
				return nil, err
			}
			redirects = append(redirects, Redirect{From: current.String(), To: checked.String(), Status: res.Status})
			current = checked
			continue
		}
		headers := map[string]string{}
		for name, values := range res.Headers {
			if strings.EqualFold(name, "set-cookie") {
				continue
			}
			headers[strings.ToLower(name)] = strings.Join(values, ", ")
		}
		setCookie := []string{}
		for _, values := range res.Headers["set-cookie"] {
			setCookie = append(setCookie, values)
		}
		return &FetchedHeaders{
			RequestedURL: raw,
			FinalURL:     current.String(),
			Method:       currentMethod,
			Status:       res.Status,
			Redirects:    redirects,
			Headers:      headers,
			SetCookie:    setCookie,
		}, nil
	}
}

// headerGet reads a header the way Headers.get does: the joined value.
func headerGet(headers map[string][]string, name string) string {
	for key, values := range headers {
		if strings.EqualFold(key, name) {
			return strings.Join(values, ", ")
		}
	}
	return ""
}
