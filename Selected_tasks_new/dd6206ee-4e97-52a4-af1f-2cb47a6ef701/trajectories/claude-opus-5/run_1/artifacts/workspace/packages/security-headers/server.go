package securityheaders

import (
	"fmt"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "security-headers"
	ServerVersion = "0.1.0"
)

// NewServer builds the security-headers MCP server around fetch options.
func NewServer(options Options) *mcp.Server {
	return &mcp.Server{
		Name:    ServerName,
		Version: ServerVersion,
		Instructions: "Grades HTTP response security headers. check_url_headers fetches a public URL (HEAD, then GET if HEAD is refused), follows a limited number of redirects " +
			"and refuses private or local addresses; grade_headers scores a header set you already have (for example from curl -I); explain_header describes one header. " +
			"Scores: Content-Security-Policy 25, Strict-Transport-Security 20, X-Frame-Options 10, X-Content-Type-Options 10, Referrer-Policy 10, Set-Cookie 10, " +
			"Permissions-Policy 5, Cross-Origin-Opener-Policy 5, Cross-Origin-Resource-Policy 5; Server, X-Powered-By and X-XSS-Protection are reported without points. " +
			"A high grade means the headers are well configured, not that the site is secure.",
		Tools: []*mcp.Tool{
			{
				Name:  "check_url_headers",
				Title: "Fetch and grade a URL's security headers",
				Description: "Send a HEAD request (GET when the server answers 405 or 501, or when method is GET) to a public http or https URL, follow up to max_redirects redirects " +
					"(default 5) and grade the final response's security headers. Returns the final URL, status, redirect chain, every response header, and per-header " +
					"pass/warn/fail/info checks with explanations, recommendations and an overall grade from A+ to F. Refuses URLs whose host is localhost, a .local or " +
					".internal name, or resolves to a private, loopback, link-local or cloud-metadata address. The response body is never downloaded.",
				Params: []*mcp.Param{
					mcp.Str("url").Len(8, 2048).Desc("Absolute http:// or https:// URL."),
					mcp.Enum("method", "HEAD", "GET").Optional().Desc("Default HEAD."),
					mcp.Int("max_redirects").Range(0, MaxRedirects).Optional().Desc("Default 5."),
				},
				Annotations: mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: true},
				Handler:     func(args mcp.Args) mcp.Result { return checkURLTool(options, args) },
			},
			{
				Name:  "grade_headers",
				Title: "Grade a supplied header set",
				Description: "Grade response headers you already have, without any network access. Pass headers as an object of name to value (names are case-insensitive; " +
					"Set-Cookie may be an array). Returns the same per-header checks and overall grade as check_url_headers. Set https to false when the response came over plain HTTP.",
				Params: []*mcp.Param{
					mcp.Record("headers", 200, mcp.Union("",
						mcp.Str("").MaxLen(16384),
						mcp.Array("", mcp.Str("").MaxLen(16384)).MaxItems(50),
					)).Desc("Response headers, name to value."),
					mcp.Bool("https").Optional().Desc("Whether the response was served over HTTPS. Default true."),
				},
				Annotations: mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
				Handler:     gradeTool,
			},
			{
				Name:        "explain_header",
				Title:       "Explain a security header",
				Description: fmt.Sprintf("Describe what one response header does, the recommended value and a reference link. Headers: %s.", strings.Join(GradedHeaders, ", ")),
				Params:      []*mcp.Param{mcp.Enum("header", GradedHeaders...)},
				Annotations: mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false},
				Handler:     explainTool,
			},
		},
	}
}

func checkValue(c Check) jsval.Value {
	value := jsval.NullValue()
	if c.HasValue {
		value = jsval.S(c.Value)
	}
	// The key order follows the originals: the shared base first, then the verdict.
	return jsval.O(
		jsval.P("header", jsval.S(c.Header)),
		jsval.P("value", value),
		jsval.P("max_points", jsval.I(c.MaxPoints)),
		jsval.P("status", jsval.S(c.Status)),
		jsval.P("points", jsval.I(c.Points)),
		jsval.P("explanation", jsval.S(c.Explanation)),
		jsval.P("recommendation", jsval.S(c.Recommendation)),
	)
}

func reportValue(report Report) jsval.Value {
	checks := make([]jsval.Value, 0, len(report.Checks))
	for _, c := range report.Checks {
		checks = append(checks, checkValue(c))
	}
	return jsval.O(
		jsval.P("grade", jsval.S(report.Grade)),
		jsval.P("score", jsval.I(report.Score)),
		jsval.P("max_score", jsval.I(report.MaxScore)),
		jsval.P("checks", jsval.A(checks...)),
		jsval.P("notes", jsval.Strings(report.Notes)),
	)
}

func checkURLTool(options Options, args mcp.Args) mcp.Result {
	method := args.StrOr("method", "HEAD")
	call := options
	if args.Has("max_redirects") {
		call.MaxRedirects = args.Int("max_redirects", DefaultMaxRedirects)
		call.HasMaxRedirects = true
	}
	fetched, err := FetchHeaders(args.Str("url"), method, call)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	headers := jsval.NewObj()
	for _, h := range fetched.Headers {
		headers.Set(h.Name, jsval.S(h.Value))
	}
	redirects := make([]jsval.Value, 0, len(fetched.Redirects))
	for _, r := range fetched.Redirects {
		redirects = append(redirects, jsval.O(
			jsval.P("from", jsval.S(r.From)),
			jsval.P("to", jsval.S(r.To)),
			jsval.P("status", jsval.I(r.Status)),
		))
	}
	set := HeaderSet{Headers: fetched.Headers, SetCookie: fetched.SetCookie, HTTPS: strings.HasPrefix(fetched.FinalURL, "https:")}
	return mcp.JSONResult(jsval.O(
		jsval.P("requested_url", jsval.S(fetched.RequestedURL)),
		jsval.P("final_url", jsval.S(fetched.FinalURL)),
		jsval.P("method", jsval.S(fetched.Method)),
		jsval.P("status", jsval.I(fetched.Status)),
		jsval.P("redirects", jsval.A(redirects...)),
		jsval.P("headers", headers.Value()),
		jsval.P("set_cookie", jsval.Strings(fetched.SetCookie)),
		jsval.P("report", reportValue(GradeHeaders(set))),
	))
}

func gradeTool(args mcp.Args) mcp.Result {
	headers := args.Value("headers")
	if len(headers.Keys()) > 200 {
		return mcp.Fail("At most 200 headers.")
	}
	return mcp.JSONResult(reportValue(GradeHeaders(ToHeaderSet(headers, args.BoolOr("https", true)))))
}

func explainTool(args mcp.Args) mcp.Result {
	header := args.Str("header")
	doc := HeaderDocs[header]
	return mcp.JSONResult(jsval.O(
		jsval.P("header", jsval.S(header)),
		jsval.P("purpose", jsval.S(doc.Purpose)),
		jsval.P("recommended", jsval.S(doc.Recommended)),
		jsval.P("reference", jsval.S(doc.Reference)),
	))
}
