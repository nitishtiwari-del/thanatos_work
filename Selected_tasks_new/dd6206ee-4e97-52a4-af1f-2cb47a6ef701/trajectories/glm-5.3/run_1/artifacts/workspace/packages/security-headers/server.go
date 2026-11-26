package securityheaders

import (
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "security-headers"
	ServerVersion = "0.1.0"
)

func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: jsval.MustStringify(value, 1)}
}

func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

func readOnlyAnnotations(openWorld bool) *jsval.Obj {
	annotations := jsval.NewObj()
	annotations.Set("readOnlyHint", true)
	annotations.Set("destructiveHint", false)
	annotations.Set("idempotentHint", true)
	annotations.Set("openWorldHint", openWorld)
	return annotations
}

// NewServer wires the three tools in the original's order.
func NewServer() *mcpserver.Server {
	return NewServerWithOptions(Options{})
}

// NewServerWithOptions lets tests inject the fetch and resolver.
func NewServerWithOptions(options Options) *mcpserver.Server {
	server := mcpserver.New(ServerName, ServerVersion,
		"Grades HTTP response security headers. check_url_headers fetches a public URL (HEAD, then GET if HEAD is refused), follows a limited number of redirects "+
			"and refuses private or local addresses; grade_headers scores a header set you already have (for example from curl -I); explain_header describes one header. "+
			"Scores: Content-Security-Policy 25, Strict-Transport-Security 20, X-Frame-Options 10, X-Content-Type-Options 10, Referrer-Policy 10, Set-Cookie 10, "+
			"Permissions-Policy 5, Cross-Origin-Opener-Policy 5, Cross-Origin-Resource-Policy 5; Server, X-Powered-By and X-XSS-Protection are reported without points. "+
			"A high grade means the headers are well configured, not that the site is secure.")

	server.RegisterTool(&mcpserver.Tool{
		Name:  "check_url_headers",
		Title: "Fetch and grade a URL's security headers",
		Description: "Send a HEAD request (GET when the server answers 405 or 501, or when method is GET) to a public http or https URL, follow up to max_redirects redirects " +
			"(default 5) and grade the final response's security headers. Returns the final URL, status, redirect chain, every response header, and per-header " +
			"pass/warn/fail/info checks with explanations, recommendations and an overall grade from A+ to F. Refuses URLs whose host is localhost, a .local or " +
			".internal name, or resolves to a private, loopback, link-local or cloud-metadata address. The response body is never downloaded.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "url", Schema: mcpserver.String().Min(8).Max(2048).Describe("Absolute http:// or https:// URL.")},
			mcpserver.Field{Name: "method", Schema: mcpserver.Enum("HEAD", "GET").Optional().Describe("Default HEAD.")},
			mcpserver.Field{Name: "max_redirects", Schema: mcpserver.Number().Int().Min(0).Max(MaxRedirects).Optional().Describe("Default 5.")},
		),
		Annotations: readOnlyAnnotations(true),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			url, _ := args.GetString("url")
			method, _ := args.GetString("method")
			if method == "" {
				method = "HEAD"
			}
			maxRedirects := 0
			hasMaxRedirects := false
			if v, ok := args.GetNumber("max_redirects"); ok {
				maxRedirects = int(v)
				hasMaxRedirects = true
			}
			if hasMaxRedirects {
				options.MaxRedirects = maxRedirects
			}
			fetched, err := FetchHeaders(url, method, options)
			if err != nil {
				return failResult(err.Error()), nil
			}
			result := jsval.NewObj()
			result.Set("requested_url", fetched.RequestedURL)
			result.Set("final_url", fetched.FinalURL)
			result.Set("method", fetched.Method)
			result.Set("status", float64(fetched.Status))
			redirects := &jsval.Arr{}
			for _, redirect := range fetched.Redirects {
				r := jsval.NewObj()
				r.Set("from", redirect.From)
				r.Set("to", redirect.To)
				r.Set("status", float64(redirect.Status))
				redirects.Append(r)
			}
			result.Set("redirects", redirects)
			headers := jsval.NewObj()
			for _, name := range sortedKeys(fetched.Headers) {
				headers.Set(name, fetched.Headers[name])
			}
			result.Set("headers", headers)
			setCookie := &jsval.Arr{}
			for _, c := range fetched.SetCookie {
				setCookie.Append(c)
			}
			result.Set("set_cookie", setCookie)
			result.Set("report", GradeHeaders(HeaderSet{
				Headers: fetched.Headers, SetCookie: fetched.SetCookie,
				HTTPS: strings.HasPrefix(fetched.FinalURL, "https:"),
			}).ToJSON())
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "grade_headers",
		Title: "Grade a supplied header set",
		Description: "Grade response headers you already have, without any network access. Pass headers as an object of name to value (names are case-insensitive; " +
			"Set-Cookie may be an array). Returns the same per-header checks and overall grade as check_url_headers. Set https to false when the response came over plain HTTP.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "headers", Schema: mcpserver.Record(mcpserver.String().Min(1).Max(200), mcpserver.Union(mcpserver.String().Max(16384), mcpserver.Array(mcpserver.String().Max(16384)).Max(50))).Describe("Response headers, name to value.")},
			mcpserver.Field{Name: "https", Schema: mcpserver.Boolean().Optional().Describe("Whether the response was served over HTTPS. Default true.")},
		),
		Annotations: readOnlyAnnotations(false),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			https := true
			if v, ok := args.GetBool("https"); ok {
				https = v
			}
			raw, _ := args.Get("headers")
			headers, isObj := raw.(*jsval.Obj)
			if !isObj {
				return failResult("headers must be an object"), nil
			}
			if headers.Len() > 200 {
				return failResult("At most 200 headers."), nil
			}
			// The original iterates the object's entries in insertion order;
			// jsval keeps that order for the Set-Cookie list.
			entries := headers.Entries()
			values := map[string]jsval.Value{}
			setCookieOrdered := []string{}
			for _, entry := range entries {
				name := strings.ToLower(strings.TrimSpace(entry.Key))
				if name == "set-cookie" {
					if arr, ok := entry.Val.(*jsval.Arr); ok {
						for _, item := range arr.Items {
							if s, isStr := item.(string); isStr {
								setCookieOrdered = append(setCookieOrdered, s)
							}
						}
						continue
					}
					if s, ok := entry.Val.(string); ok {
						setCookieOrdered = append(setCookieOrdered, s)
					}
					continue
				}
				if arr, ok := entry.Val.(*jsval.Arr); ok {
					parts := make([]string, 0, len(arr.Items))
					for _, item := range arr.Items {
						if s, isStr := item.(string); isStr {
							parts = append(parts, s)
						}
					}
					values[name] = jsval.V(strings.Join(parts, ", "))
					continue
				}
				values[name] = entry.Val
			}
			set := HeaderSet{Headers: map[string]string{}, SetCookie: setCookieOrdered, HTTPS: https}
			for name, value := range values {
				if s, ok := value.(string); ok {
					set.Headers[name] = s
				}
			}
			return jsonResult(GradeHeaders(set).ToJSON()), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:        "explain_header",
		Title:       "Explain a security header",
		Description: "Describe what one response header does, the recommended value and a reference link. Headers: " + strings.Join(GradedHeaders, ", ") + ".",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "header", Schema: mcpserver.Enum(GradedHeaders...)},
		),
		Annotations: readOnlyAnnotations(false),
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			header, _ := args.GetString("header")
			return jsonResult(HeaderDocJSON(header)), nil
		},
	})

	return server
}

// sortedKeys lists a map's keys so the output is deterministic; the original
// prints them in the response's order, which net/http also delivers sorted
// per name but unspecified across names, so both sides stay stable.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

// itoa keeps the message building short.
func itoa(n int) string { return strconv.Itoa(n) }
