// Package securityheaders fetches a URL's response headers and grades them. The fetcher
// refuses private, loopback, link-local and metadata addresses, follows a limited number of
// redirects with the same checks on every hop, times out, and never reads the body.
package securityheaders

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Defaults of the fetcher.
const (
	DefaultTimeout      = 10 * time.Second
	DefaultMaxRedirects = 5
	MaxRedirects        = 10
)

// FetchRequest is one HTTP request the fetcher wants to make.
type FetchRequest struct {
	URL    string
	Method string
}

// FetchResponse is the part of an HTTP response the fetcher reads.
type FetchResponse struct {
	Status    int
	Headers   []HeaderField
	SetCookie []string
}

// HeaderField is one response header.
type HeaderField struct {
	Name  string
	Value string
}

// Header returns the value of a header, matching names case-insensitively.
func (r *FetchResponse) Header(name string) (string, bool) {
	for _, h := range r.Headers {
		if strings.EqualFold(h.Name, name) {
			return h.Value, true
		}
	}
	return "", false
}

// Options configure the fetcher. Tests substitute the fetch and resolve hooks.
type Options struct {
	Fetch           func(FetchRequest) (*FetchResponse, error)
	Resolve         func(host string) ([]string, error)
	Timeout         time.Duration
	MaxRedirects    int
	HasMaxRedirects bool
}

// Fetched is the outcome of a successful fetch.
type Fetched struct {
	RequestedURL string
	FinalURL     string
	Method       string
	Redirects    []Redirect
	Status       int
	Headers      []HeaderField
	SetCookie    []string
}

// Redirect is one hop of a redirect chain.
type Redirect struct {
	From   string
	To     string
	Status int
}

// UnsafeURLError marks a URL the fetcher refuses to contact.
type UnsafeURLError struct{ Message string }

func (e *UnsafeURLError) Error() string { return e.Message }

func unsafef(format string, args ...any) error {
	return &UnsafeURLError{Message: fmt.Sprintf(format, args...)}
}

func ipv4ToInt(ip string) uint32 {
	var n uint32
	for _, octet := range strings.Split(ip, ".") {
		value, _ := strconv.Atoi(octet)
		n = n<<8 + uint32(value)
	}
	return n
}

var blockedV4 = []struct {
	base string
	bits uint
}{
	{"0.0.0.0", 8},
	{"10.0.0.0", 8},
	{"100.64.0.0", 10},
	{"127.0.0.0", 8},
	{"169.254.0.0", 16},
	{"172.16.0.0", 12},
	{"192.0.0.0", 24},
	{"192.168.0.0", 16},
	{"198.18.0.0", 15},
	{"224.0.0.0", 4},
	{"240.0.0.0", 4},
}

// IsPrivateIPv4 reports whether an IPv4 literal is in a private or reserved range.
func IsPrivateIPv4(ip string) bool {
	n := ipv4ToInt(ip)
	for _, block := range blockedV4 {
		if n>>(32-block.bits) == ipv4ToInt(block.base)>>(32-block.bits) {
			return true
		}
	}
	return false
}

var (
	mappedV4   = regexp.MustCompile(`^::ffff:(\d+\.\d+\.\d+\.\d+)$`)
	linkLocal6 = regexp.MustCompile(`^fe[89ab]`)
	unique6    = regexp.MustCompile(`^f[cd]`)
	multicast6 = regexp.MustCompile(`^ff`)
)

// IsPrivateIPv6 reports whether an IPv6 literal is in a private or reserved range.
func IsPrivateIPv6(ip string) bool {
	lower := strings.Trim(strings.ToLower(ip), "[]")
	if lower == "::" || lower == "::1" {
		return true
	}
	if m := mappedV4.FindStringSubmatch(lower); m != nil {
		return IsPrivateIPv4(m[1])
	}
	first := strings.Split(lower, ":")[0]
	switch {
	case linkLocal6.MatchString(first):
		return true
	case unique6.MatchString(first):
		return true
	case first == "" || first == "0":
		return true
	case multicast6.MatchString(first):
		return true
	}
	return false
}

// IsPrivateAddress reports whether an address literal is private, reserved, or not an
// address at all.
func IsPrivateAddress(ip string) bool {
	switch ipKind(ip) {
	case 4:
		return IsPrivateIPv4(ip)
	case 6:
		return IsPrivateIPv6(ip)
	default:
		return true
	}
}

// ipKind reports 4, 6 or 0 the way net.isIP does.
func ipKind(value string) int {
	parsed := net.ParseIP(value)
	if parsed == nil {
		return 0
	}
	if strings.Contains(value, ":") {
		return 6
	}
	if parsed.To4() != nil {
		return 4
	}
	return 6
}

// IsBlockedHostname reports whether a host name is local by convention.
func IsBlockedHostname(hostname string) bool {
	h := strings.TrimSuffix(strings.ToLower(hostname), ".")
	return h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") ||
		strings.HasSuffix(h, ".internal") || h == "metadata.google.internal"
}

func defaultResolve(host string) ([]string, error) {
	addresses, err := net.LookupHost(host)
	if err != nil {
		return nil, err
	}
	return addresses, nil
}

// URL is an absolute http or https URL with the serialisation of the URL standard.
type URL struct {
	parsed *url.URL
}

// Hostname returns the host without a port or brackets, with IPv6 literals serialised the
// way the URL standard serialises them.
func (u *URL) Hostname() string {
	host := strings.Trim(u.parsed.Hostname(), "[]")
	if strings.Contains(host, ":") {
		if ip := net.ParseIP(host); ip != nil {
			return serialiseIPv6(ip)
		}
	}
	return host
}

// serialiseIPv6 renders an IPv6 address the way the URL standard does: the pieces in
// hexadecimal with the longest run of zero pieces compressed.
func serialiseIPv6(ip net.IP) string {
	v6 := ip.To16()
	pieces := make([]uint16, 8)
	for i := range pieces {
		pieces[i] = uint16(v6[2*i])<<8 | uint16(v6[2*i+1])
	}
	bestStart, bestLength, start, length := -1, 0, -1, 0
	for i, piece := range pieces {
		if piece == 0 {
			if start < 0 {
				start = i
			}
			length++
			if length > bestLength {
				bestStart, bestLength = start, length
			}
			continue
		}
		start, length = -1, 0
	}
	if bestLength < 2 {
		bestStart, bestLength = -1, 0
	}
	out := ""
	for i := 0; i < 8; i++ {
		if bestStart >= 0 && i == bestStart {
			if i == 0 {
				out += ":"
			}
			out += ":"
			i += bestLength - 1
			continue
		}
		out += strconv.FormatUint(uint64(pieces[i]), 16)
		if i < 7 {
			out += ":"
		}
	}
	return strings.TrimSuffix(out, ":")
}

// Scheme returns the URL scheme with its colon, as URL.protocol does.
func (u *URL) Scheme() string { return u.parsed.Scheme + ":" }

// String serialises the URL the way URL.toString does.
func (u *URL) String() string {
	clone := *u.parsed
	if clone.Path == "" {
		clone.Path = "/"
	}
	host := strings.ToLower(clone.Host)
	switch {
	case clone.Scheme == "http" && strings.HasSuffix(host, ":80"):
		host = strings.TrimSuffix(host, ":80")
	case clone.Scheme == "https" && strings.HasSuffix(host, ":443"):
		host = strings.TrimSuffix(host, ":443")
	}
	clone.Host = host
	clone.User = nil
	return clone.String()
}

// Origin returns the scheme and host, as URL.origin does.
func (u *URL) Origin() string {
	return u.parsed.Scheme + "://" + strings.ToLower(u.parsed.Host)
}

// Resolve resolves a possibly relative location against this URL.
func (u *URL) Resolve(location string) (string, error) {
	ref, err := url.Parse(location)
	if err != nil {
		return "", err
	}
	return (&URL{parsed: u.parsed.ResolveReference(ref)}).String(), nil
}

// ParseURL parses an absolute URL, rejecting what the URL constructor rejects.
func ParseURL(raw string) (*URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || strings.ContainsAny(raw, " ") {
		return nil, fmt.Errorf("invalid URL")
	}
	if parsed.Opaque != "" {
		return &URL{parsed: parsed}, nil
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("invalid URL")
	}
	return &URL{parsed: parsed}, nil
}

// AssertPublicURL parses a URL and refuses anything that is not a public http(s) target.
func AssertPublicURL(raw string, resolve func(string) ([]string, error)) (*URL, error) {
	target, err := ParseURL(raw)
	if err != nil {
		return nil, unsafef("%s is not an absolute URL", jsval.Quote(raw))
	}
	if target.Scheme() != "http:" && target.Scheme() != "https:" {
		return nil, unsafef("only http and https URLs are supported, not %s", target.Scheme())
	}
	if target.parsed.User != nil && (target.parsed.User.Username() != "" || hasPassword(target.parsed.User)) {
		return nil, unsafef("URLs with embedded credentials are refused")
	}
	host := target.Hostname()
	if IsBlockedHostname(host) {
		return nil, unsafef("%s is a local hostname; only public hosts are fetched", host)
	}
	if ipKind(host) != 0 {
		if IsPrivateAddress(host) {
			return nil, unsafef("%s is a private, loopback, link-local or reserved address", host)
		}
		return target, nil
	}
	addresses, err := resolve(host)
	if err != nil {
		return nil, unsafef("%s does not resolve: %s", host, err)
	}
	if len(addresses) == 0 {
		return nil, unsafef("%s does not resolve to any address", host)
	}
	for _, address := range addresses {
		if IsPrivateAddress(address) {
			return nil, unsafef("%s resolves to %s, a private or reserved address; refusing to fetch", host, address)
		}
	}
	return target, nil
}

func hasPassword(user *url.Userinfo) bool {
	_, ok := user.Password()
	return ok
}

// FetchHeaders fetches the response headers of a public URL, following redirects.
func FetchHeaders(raw, method string, options Options) (*Fetched, error) {
	fetch := options.Fetch
	if fetch == nil {
		fetch = httpFetch(options.Timeout)
	}
	resolve := options.Resolve
	if resolve == nil {
		resolve = defaultResolve
	}
	maxRedirects := DefaultMaxRedirects
	if options.HasMaxRedirects {
		maxRedirects = options.MaxRedirects
	}
	if maxRedirects > MaxRedirects {
		maxRedirects = MaxRedirects
	}
	redirects := []Redirect{}
	current, err := AssertPublicURL(raw, resolve)
	if err != nil {
		return nil, err
	}
	currentMethod := method
	for hop := 0; ; hop++ {
		res, err := fetch(FetchRequest{URL: current.String(), Method: currentMethod})
		if err != nil {
			return nil, fmt.Errorf("request to %s failed: %s", current.Origin(), err)
		}
		if currentMethod == "HEAD" && (res.Status == 405 || res.Status == 501) {
			currentMethod = "GET"
			continue
		}
		location, hasLocation := res.Header("location")
		if res.Status >= 300 && res.Status < 400 && hasLocation {
			if hop >= maxRedirects {
				return nil, fmt.Errorf("more than %d redirects (last: %s -> %s)", maxRedirects, current.String(), location)
			}
			resolved, err := current.Resolve(location)
			if err != nil {
				return nil, unsafef("%s is not an absolute URL", jsval.Quote(location))
			}
			next, err := AssertPublicURL(resolved, resolve)
			if err != nil {
				return nil, err
			}
			redirects = append(redirects, Redirect{From: current.String(), To: next.String(), Status: res.Status})
			current = next
			continue
		}
		headers := []HeaderField{}
		for _, h := range res.Headers {
			if strings.ToLower(h.Name) != "set-cookie" {
				headers = append(headers, HeaderField{Name: strings.ToLower(h.Name), Value: h.Value})
			}
		}
		setCookie := res.SetCookie
		if setCookie == nil {
			setCookie = []string{}
		}
		return &Fetched{
			RequestedURL: raw,
			FinalURL:     current.String(),
			Method:       currentMethod,
			Redirects:    redirects,
			Status:       res.Status,
			Headers:      headers,
			SetCookie:    setCookie,
		}, nil
	}
}

// httpFetch performs a real request, never following redirects and never reading the body.
func httpFetch(timeout time.Duration) func(FetchRequest) (*FetchResponse, error) {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return func(req FetchRequest) (*FetchResponse, error) {
		client := &http.Client{
			Timeout: timeout,
			// Redirects are followed by the caller, which re-checks every hop.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		httpReq, err := http.NewRequest(req.Method, req.URL, nil)
		if err != nil {
			return nil, err
		}
		httpReq.Header.Set("user-agent", "mcp-security-headers/0.1 (+https://github.com/basitalisandhu/dev-mcp-servers)")
		httpReq.Header.Set("accept", "*/*")
		res, err := client.Do(httpReq)
		if err != nil {
			return nil, err
		}
		defer func() {
			_ = res.Body.Close()
		}()
		// Header order follows the sorted list the Headers class exposes.
		names := make([]string, 0, len(res.Header))
		for name := range res.Header {
			names = append(names, strings.ToLower(name))
		}
		sort.Strings(names)
		fields := []HeaderField{}
		for _, name := range names {
			if name == "set-cookie" {
				continue
			}
			fields = append(fields, HeaderField{Name: name, Value: strings.Join(res.Header.Values(name), ", ")})
		}
		return &FetchResponse{Status: res.StatusCode, Headers: fields, SetCookie: res.Header.Values("Set-Cookie")}, nil
	}
}
