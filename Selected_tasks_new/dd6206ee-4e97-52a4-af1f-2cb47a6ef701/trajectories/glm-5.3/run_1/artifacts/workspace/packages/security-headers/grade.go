package securityheaders

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Status is one check's outcome.
type Status string

const (
	StatusPass Status = "pass"
	StatusWarn Status = "warn"
	StatusFail Status = "fail"
	StatusInfo Status = "info"
)

// Check is one header's grading, in the JSON shape the tool returns.
type Check struct {
	Header         string
	Status         Status
	Value          *string
	Points         int
	MaxPoints      int
	Explanation    string
	Recommendation string
}

// ToJSON renders the check with the original's key order.
func (c Check) ToJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("header", c.Header)
	if c.Value == nil {
		o.Set("value", nil)
	} else {
		o.Set("value", *c.Value)
	}
	o.Set("max_points", float64(c.MaxPoints))
	o.Set("status", string(c.Status))
	o.Set("points", float64(c.Points))
	o.Set("explanation", c.Explanation)
	o.Set("recommendation", c.Recommendation)
	return o
}

// Report is the overall grading.
type Report struct {
	Grade    string
	Score    int
	MaxScore int
	Checks   []Check
	Notes    []string
}

// ToJSON renders the report with the original's key order.
func (r Report) ToJSON() *jsval.Obj {
	o := jsval.NewObj()
	o.Set("grade", r.Grade)
	o.Set("score", float64(r.Score))
	o.Set("max_score", float64(r.MaxScore))
	checks := &jsval.Arr{}
	for _, c := range r.Checks {
		checks.Append(c.ToJSON())
	}
	o.Set("checks", checks)
	notes := &jsval.Arr{}
	for _, n := range r.Notes {
		notes.Append(n)
	}
	o.Set("notes", notes)
	return o
}

// GradedHeaders lists the headers the tools know, in the original's order.
var GradedHeaders = []string{
	"content-security-policy", "strict-transport-security", "x-frame-options",
	"x-content-type-options", "referrer-policy", "permissions-policy",
	"cross-origin-opener-policy", "cross-origin-resource-policy",
	"x-xss-protection", "server", "x-powered-by", "set-cookie",
}

type headerDoc struct {
	Purpose     string
	Recommended string
	Reference   string
}

// HeaderDocs describes every graded header.
var HeaderDocs = map[string]headerDoc{
	"content-security-policy": {
		Purpose:     "Tells the browser which sources of scripts, styles, frames and other resources the page may load, which is the strongest mitigation for cross-site scripting and clickjacking.",
		Recommended: "default-src 'self'; script-src 'self' 'nonce-<random>'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/Content-Security-Policy",
	},
	"strict-transport-security": {
		Purpose:     "Instructs browsers to use HTTPS for every future request to the host, which blocks protocol-downgrade attacks and cookie hijacking over plain HTTP.",
		Recommended: "max-age=31536000; includeSubDomains; preload",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/Strict-Transport-Security",
	},
	"x-frame-options": {
		Purpose:     "Stops other sites from framing the page, which prevents clickjacking. Superseded by the CSP frame-ancestors directive but still read by older browsers.",
		Recommended: "DENY (or SAMEORIGIN if the site frames itself)",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/X-Frame-Options",
	},
	"x-content-type-options": {
		Purpose:     "Prevents MIME type sniffing, so a file served as text is never executed as a script.",
		Recommended: "nosniff",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/X-Content-Type-Options",
	},
	"referrer-policy": {
		Purpose:     "Controls how much of the current URL is sent in the Referer header on navigation and subresource requests, which limits leakage of paths and query strings.",
		Recommended: "strict-origin-when-cross-origin (or no-referrer for the most privacy)",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/Referrer-Policy",
	},
	"permissions-policy": {
		Purpose:     "Disables browser features such as camera, microphone, geolocation and payment for the page and for embedded frames.",
		Recommended: "camera=(), microphone=(), geolocation=(), payment=(), usb=()",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/Permissions-Policy",
	},
	"cross-origin-opener-policy": {
		Purpose:     "Isolates the browsing context from cross-origin openers so another site cannot hold a reference to the window.",
		Recommended: "same-origin",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/Cross-Origin-Opener-Policy",
	},
	"cross-origin-resource-policy": {
		Purpose:     "Blocks other origins from reading the resource in no-cors requests, which mitigates speculative side-channel leaks.",
		Recommended: "same-origin (or same-site)",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/Cross-Origin-Resource-Policy",
	},
	"x-xss-protection": {
		Purpose:     "Legacy filter of old browsers. Modern browsers ignore it and the filter itself caused vulnerabilities; the header should be absent or 0.",
		Recommended: "omit it, or send 0",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/X-XSS-Protection",
	},
	"server": {
		Purpose:     "Names the server software. Version strings help attackers pick exploits; the header carries no benefit for clients.",
		Recommended: "omit it or send a product name without a version",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/Server",
	},
	"x-powered-by": {
		Purpose:     "Names the application framework. Pure information disclosure.",
		Recommended: "omit it",
		Reference:   "https://owasp.org/www-project-secure-headers/",
	},
	"set-cookie": {
		Purpose:     "Cookie attributes decide whether a cookie is sent over plain HTTP, readable from JavaScript, or attached to cross-site requests.",
		Recommended: "Secure; HttpOnly; SameSite=Lax (or Strict) on every session cookie, and a __Host- prefix where possible",
		Reference:   "https://developer.mozilla.org/docs/Web/HTTP/Headers/Set-Cookie",
	},
}

// HeaderDocJSON words the explain_header result.
func HeaderDocJSON(header string) *jsval.Obj {
	doc := HeaderDocs[header]
	o := jsval.NewObj()
	o.Set("header", header)
	o.Set("purpose", doc.Purpose)
	o.Set("recommended", doc.Recommended)
	o.Set("reference", doc.Reference)
	return o
}

// HeaderSet is the normalised input to GradeHeaders.
type HeaderSet struct {
	Headers   map[string]string
	SetCookie []string
	HTTPS     bool
}

// parseCsp splits a policy into directives, keeping the first of duplicates.
func parseCsp(value string) map[string][]string {
	directives := map[string][]string{}
	for _, part := range strings.Split(value, ";") {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		name := strings.ToLower(fields[0])
		if _, ok := directives[name]; !ok {
			directives[name] = fields[1:]
		}
	}
	return directives
}

func strPtr(s string) *string { return &s }

// isEmpty reports a value the original's JS treats as missing: null or the
// empty string, both falsy.
func isEmpty(value *string) bool { return value == nil || *value == "" }

func cspCheck(value *string, reportOnly *string) Check {
	base := Check{Header: "content-security-policy", Value: value, MaxPoints: 25}
	if isEmpty(value) {
		explanation := "No Content-Security-Policy header. The browser will load scripts from any origin and inline scripts injected by an attacker will run."
		if reportOnly != nil {
			explanation = "Only a Content-Security-Policy-Report-Only header is set. Report-only policies are never enforced."
		}
		base.Status = StatusFail
		base.Points = 0
		base.Explanation = explanation
		base.Recommendation = "Add: " + HeaderDocs["content-security-policy"].Recommended
		return base
	}
	d := parseCsp(*value)
	problems := []string{}
	points := 25
	var scriptSrc []string
	if sources, ok := d["script-src"]; ok {
		scriptSrc = sources
	} else if sources, ok := d["default-src"]; ok {
		scriptSrc = sources
	}
	_, hasDefault := d["default-src"]
	_, hasScript := d["script-src"]
	if !hasDefault && !hasScript {
		problems = append(problems, "neither default-src nor script-src is set, so script loading is unrestricted")
		points -= 15
	}
	if scriptSrc != nil {
		hasNonceOrHash := false
		for _, source := range scriptSrc {
			if strings.HasPrefix(source, "'nonce-") || strings.HasPrefix(source, "'sha256-") ||
				strings.HasPrefix(source, "'sha384-") || strings.HasPrefix(source, "'sha512-") {
				hasNonceOrHash = true
			}
		}
		if containsExactly(scriptSrc, "'unsafe-inline'") && !hasNonceOrHash {
			problems = append(problems, "script-src allows 'unsafe-inline' without a nonce or hash, which permits injected inline scripts")
			points -= 10
		}
		if containsExactly(scriptSrc, "'unsafe-eval'") {
			problems = append(problems, "script-src allows 'unsafe-eval'")
			points -= 5
		}
		if containsExactly(scriptSrc, "*") || containsSchemeSource(scriptSrc) {
			problems = append(problems, "script-src allows any host (* or a bare scheme)")
			points -= 10
		}
		if containsExactly(scriptSrc, "data:") {
			problems = append(problems, "script-src allows data: URIs")
			points -= 5
		}
	}
	if _, ok := d["object-src"]; !ok {
		if !containsExactly(d["default-src"], "'none'") {
			problems = append(problems, "object-src is not set to 'none' (plugins such as Flash-style embeds can run scripts)")
			points -= 3
		}
	}
	if _, ok := d["base-uri"]; !ok {
		problems = append(problems, "base-uri is not set, so an injected <base> tag can redirect relative script URLs")
		points -= 3
	}
	if _, ok := d["frame-ancestors"]; !ok {
		problems = append(problems, "frame-ancestors is not set, so clickjacking protection relies on X-Frame-Options alone")
		points -= 2
	}
	if points < 0 {
		points = 0
	}
	base.Points = points
	switch {
	case points == 25:
		base.Status = StatusPass
	case points >= 12:
		base.Status = StatusWarn
	default:
		base.Status = StatusFail
	}
	if len(problems) > 0 {
		base.Explanation = "Policy present but: " + strings.Join(problems, "; ") + "."
		base.Recommendation = "Tighten the policy. A strong baseline: " + HeaderDocs["content-security-policy"].Recommended
	} else {
		base.Explanation = "Policy present with restricted script sources, object-src, base-uri and frame-ancestors."
		base.Recommendation = "Keep it, and add a nonce-based script-src if you still rely on host allowlists."
	}
	return base
}

func containsExactly(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// containsSchemeSource reports a bare scheme source such as http: or https:.
func containsSchemeSource(values []string) bool {
	for _, v := range values {
		if v == "http:" || v == "https:" {
			return true
		}
	}
	return false
}

var maxAgeRe = regexp.MustCompile(`(?i)max-age\s*=\s*"?(\d+)`)

func hstsCheck(value *string, https bool) Check {
	base := Check{Header: "strict-transport-security", Value: value, MaxPoints: 20}
	if !https {
		base.Status = StatusInfo
		base.Points = 0
		base.Explanation = "The URL was fetched over plain HTTP; browsers ignore HSTS on HTTP responses."
		base.Recommendation = "Serve the site over HTTPS and send HSTS there."
		return base
	}
	if isEmpty(value) {
		base.Status = StatusFail
		base.Points = 0
		base.Explanation = "No Strict-Transport-Security header, so a first visit over http:// can be downgraded."
		base.Recommendation = "Add: " + HeaderDocs["strict-transport-security"].Recommended
		return base
	}
	m := maxAgeRe.FindStringSubmatch(*value)
	if m == nil {
		base.Status = StatusFail
		base.Points = 0
		base.Explanation = "HSTS header has no valid max-age, so browsers ignore it."
		base.Recommendation = "Send: " + HeaderDocs["strict-transport-security"].Recommended
		return base
	}
	maxAge, _ := strconv.ParseInt(m[1], 10, 64)
	if maxAge == 0 {
		base.Status = StatusFail
		base.Points = 0
		base.Explanation = "max-age=0 clears the HSTS policy."
		base.Recommendation = "Set max-age to at least 31536000 (one year)."
		return base
	}
	points := 20
	notes := []string{}
	if maxAge < 15552000 {
		points -= 10
		notes = append(notes, "max-age "+strconv.FormatInt(maxAge, 10)+" is under 180 days")
	} else if maxAge < 31536000 {
		points -= 4
		notes = append(notes, "max-age "+strconv.FormatInt(maxAge, 10)+" is under one year")
	}
	subdomains := strings.Contains(strings.ToLower(*value), "includesubdomains")
	preload := strings.Contains(strings.ToLower(*value), "preload")
	if !subdomains {
		points -= 4
		notes = append(notes, "includeSubDomains is missing")
	}
	if !preload {
		notes = append(notes, "preload is missing (optional, needed for the browser preload list)")
	}
	base.Points = points
	maxAgeNote := false
	for _, n := range notes {
		if strings.Contains(n, "max-age") {
			maxAgeNote = true
		}
	}
	if points == 20 || (points >= 16 && !maxAgeNote) {
		base.Status = StatusPass
	} else {
		base.Status = StatusWarn
	}
	if len(notes) > 0 {
		base.Explanation = "HSTS present with max-age " + strconv.FormatInt(maxAge, 10) + ". " + strings.Join(notes, "; ") + "."
		base.Recommendation = "Send: " + HeaderDocs["strict-transport-security"].Recommended
	} else {
		base.Explanation = "HSTS present with max-age " + strconv.FormatInt(maxAge, 10) + ", includeSubDomains and preload."
		base.Recommendation = "Keep it."
	}
	return base
}

func xfoCheck(value *string, cspValue *string) Check {
	base := Check{Header: "x-frame-options", Value: value, MaxPoints: 10}
	if isEmpty(value) {
		if cspValue != nil {
			if ancestors, ok := parseCsp(*cspValue)["frame-ancestors"]; ok {
				base.Status = StatusPass
				base.Points = 10
				base.Explanation = "Absent, but CSP frame-ancestors (" + strings.Join(ancestors, " ") + ") covers modern browsers."
				base.Recommendation = "Optionally add X-Frame-Options: DENY for older browsers."
				return base
			}
		}
		base.Status = StatusFail
		base.Points = 0
		base.Explanation = "No X-Frame-Options and no CSP frame-ancestors, so any site can frame this page (clickjacking)."
		base.Recommendation = "Add X-Frame-Options: DENY and CSP frame-ancestors 'none'."
		return base
	}
	v := strings.ToUpper(strings.TrimSpace(*value))
	if v == "DENY" || v == "SAMEORIGIN" {
		base.Status = StatusPass
		base.Points = 10
		base.Explanation = v + " blocks framing by other origins."
		base.Recommendation = "Keep it, and set CSP frame-ancestors as well."
		return base
	}
	if strings.HasPrefix(v, "ALLOW-FROM") {
		base.Status = StatusWarn
		base.Points = 3
		base.Explanation = "ALLOW-FROM is obsolete and ignored by current browsers, which then apply no restriction."
		base.Recommendation = "Replace with CSP frame-ancestors listing the allowed origin."
		return base
	}
	base.Status = StatusFail
	base.Points = 0
	base.Explanation = "Unrecognised value " + jsQuote(*value) + "; browsers ignore invalid values."
	base.Recommendation = "Use DENY or SAMEORIGIN."
	return base
}

func xctoCheck(value *string) Check {
	base := Check{Header: "x-content-type-options", Value: value, MaxPoints: 10}
	if isEmpty(value) {
		base.Status = StatusFail
		base.Points = 0
		base.Explanation = "Missing, so browsers may sniff content types and execute mislabelled files as scripts."
		base.Recommendation = "Add X-Content-Type-Options: nosniff."
		return base
	}
	if strings.ToLower(strings.TrimSpace(*value)) == "nosniff" {
		base.Status = StatusPass
		base.Points = 10
		base.Explanation = "nosniff is set."
		base.Recommendation = "Keep it."
		return base
	}
	base.Status = StatusFail
	base.Points = 0
	base.Explanation = "Value " + jsQuote(*value) + " is not nosniff and has no effect."
	base.Recommendation = "Send exactly nosniff."
	return base
}

func referrerCheck(value *string) Check {
	base := Check{Header: "referrer-policy", Value: value, MaxPoints: 10}
	if isEmpty(value) {
		base.Status = StatusWarn
		base.Points = 4
		base.Explanation = "Missing. Modern browsers default to strict-origin-when-cross-origin, older ones send the full URL cross-origin."
		base.Recommendation = "Add Referrer-Policy: strict-origin-when-cross-origin."
		return base
	}
	policies := strings.Split(strings.ToLower(*value), ",")
	effective := strings.TrimSpace(policies[len(policies)-1])
	strong := map[string]bool{"no-referrer": true, "same-origin": true, "strict-origin": true, "strict-origin-when-cross-origin": true}
	weak := map[string]bool{"no-referrer-when-downgrade": true, "origin": true, "origin-when-cross-origin": true}
	if strong[effective] {
		base.Status = StatusPass
		base.Points = 10
		base.Explanation = effective + " keeps paths and query strings from leaking cross-origin."
		base.Recommendation = "Keep it."
		return base
	}
	if effective == "unsafe-url" {
		base.Status = StatusFail
		base.Points = 0
		base.Explanation = "unsafe-url sends the full URL, including query strings, to every destination over any protocol."
		base.Recommendation = "Use strict-origin-when-cross-origin."
		return base
	}
	if weak[effective] {
		base.Status = StatusWarn
		base.Points = 5
		base.Explanation = effective + " still leaks the origin or full URL in some cases."
		base.Recommendation = "Use strict-origin-when-cross-origin or no-referrer."
		return base
	}
	base.Status = StatusWarn
	base.Points = 2
	base.Explanation = "Unrecognised policy " + jsQuote(effective) + "; browsers fall back to the default."
	base.Recommendation = "Use strict-origin-when-cross-origin."
	return base
}

func permissionsCheck(value *string) Check {
	base := Check{Header: "permissions-policy", Value: value, MaxPoints: 5}
	if isEmpty(value) {
		base.Status = StatusWarn
		base.Points = 0
		base.Explanation = "Missing. Embedded frames and the page itself may request camera, microphone, geolocation and other features."
		base.Recommendation = "Add: " + HeaderDocs["permissions-policy"].Recommended
		return base
	}
	base.Status = StatusPass
	base.Points = 5
	base.Explanation = "Present with " + strconv.Itoa(len(strings.Split(*value, ","))) + " directive(s)."
	base.Recommendation = "Review that unused features are disabled with ()."
	return base
}

func coopCheck(value *string) Check {
	base := Check{Header: "cross-origin-opener-policy", Value: value, MaxPoints: 5}
	if isEmpty(value) {
		base.Status = StatusInfo
		base.Points = 0
		base.Explanation = "Missing. Cross-origin pages that open this one keep a window reference (needed only for some OAuth popups)."
		base.Recommendation = "Add Cross-Origin-Opener-Policy: same-origin unless you rely on cross-origin window.opener."
		return base
	}
	v := strings.ToLower(strings.TrimSpace(*value))
	if v == "same-origin" || v == "same-origin-allow-popups" || v == "noopener-allow-popups" {
		base.Status = StatusPass
		base.Points = 5
		base.Explanation = v + " isolates the browsing context group."
		base.Recommendation = "Keep it."
		return base
	}
	base.Status = StatusInfo
	base.Points = 1
	base.Explanation = v + " provides no isolation."
	base.Recommendation = "Use same-origin."
	return base
}

func corpCheck(value *string) Check {
	base := Check{Header: "cross-origin-resource-policy", Value: value, MaxPoints: 5}
	if isEmpty(value) {
		base.Status = StatusInfo
		base.Points = 0
		base.Explanation = "Missing. Other origins can embed this resource in no-cors requests."
		base.Recommendation = "Add Cross-Origin-Resource-Policy: same-origin for private resources."
		return base
	}
	v := strings.ToLower(strings.TrimSpace(*value))
	if v == "same-origin" || v == "same-site" {
		base.Status = StatusPass
		base.Points = 5
		base.Explanation = v + " blocks cross-origin no-cors reads."
		base.Recommendation = "Keep it."
		return base
	}
	base.Status = StatusInfo
	base.Points = 1
	base.Explanation = v + " allows any origin to embed the resource (fine for public assets)."
	base.Recommendation = "Use same-origin for private resources."
	return base
}

func xssCheck(value *string) Check {
	base := Check{Header: "x-xss-protection", Value: value, MaxPoints: 0}
	if value == nil || strings.TrimSpace(*value) == "0" {
		base.Status = StatusPass
		base.Points = 0
		if value != nil {
			base.Explanation = "Set to 0, which disables the legacy filter."
		} else {
			base.Explanation = "Absent, which is correct for modern browsers."
		}
		base.Recommendation = "Nothing to do."
		return base
	}
	base.Status = StatusWarn
	base.Points = 0
	base.Explanation = "The legacy XSS auditor is enabled. It is removed from current browsers and introduced information leaks in old ones."
	base.Recommendation = "Remove the header or send X-XSS-Protection: 0, and rely on CSP."
	return base
}

func disclosureCheck(header string, value *string) Check {
	base := Check{Header: header, Value: value, MaxPoints: 0}
	if isEmpty(value) {
		base.Status = StatusPass
		base.Points = 0
		base.Explanation = "Absent."
		base.Recommendation = "Nothing to do."
		return base
	}
	versioned := versionRe.MatchString(*value)
	if versioned {
		base.Status = StatusWarn
		base.Explanation = "Discloses software and version (" + *value + "), which helps attackers select exploits."
	} else {
		base.Status = StatusInfo
		base.Explanation = "Discloses software (" + *value + ") without a version."
	}
	if header == "server" {
		base.Recommendation = "Remove the version string or the header."
	} else {
		base.Recommendation = "Remove the header (for example app.disable('x-powered-by') in Express)."
	}
	return base
}

// hasVersion reports whether a value looks like x.y.
func hasVersion(value string) bool {
	return versionRe.MatchString(value)
}

var versionRe = regexp.MustCompile(`\d+\.\d+`)

func cookieCheck(cookies []string, https bool) Check {
	base := Check{Header: "set-cookie", MaxPoints: 10}
	if len(cookies) == 0 {
		base.Value = nil
		base.Status = StatusInfo
		base.Points = 10
		base.Explanation = "No cookies set on this response."
		base.Recommendation = "Nothing to do."
		return base
	}
	names := make([]string, 0, len(cookies))
	for _, c := range cookies {
		names = append(names, strings.Split(c, ";")[0])
	}
	base.Value = strPtr(strings.Join(names, ", "))
	problems := []string{}
	for _, c := range cookies {
		name := strings.TrimSpace(strings.Split(c, "=")[0])
		attrs := strings.ToLower(c)
		missing := []string{}
		if https && !cookieSecureRe.MatchString(attrs) {
			missing = append(missing, "Secure")
		}
		if !cookieHttpOnlyRe.MatchString(attrs) {
			missing = append(missing, "HttpOnly")
		}
		if !cookieSameSiteRe.MatchString(attrs) {
			missing = append(missing, "SameSite")
		}
		if cookieSameSiteNoneRe.MatchString(attrs) && !cookieSecureRe.MatchString(attrs) {
			missing = append(missing, "Secure (required with SameSite=None)")
		}
		if len(missing) > 0 {
			problems = append(problems, name+" lacks "+strings.Join(missing, ", "))
		}
	}
	points := 10 - len(problems)*4
	if points < 0 {
		points = 0
	}
	base.Points = points
	if len(problems) > 0 {
		base.Status = StatusWarn
		base.Explanation = strconv.Itoa(len(cookies)) + " cookie(s); " + strings.Join(problems, "; ") + "."
		base.Recommendation = "Add Secure, HttpOnly and SameSite=Lax (or Strict) to session cookies; use the __Host- prefix to bind them to the host."
	} else {
		base.Status = StatusPass
		base.Explanation = strconv.Itoa(len(cookies)) + " cookie(s) with Secure, HttpOnly and SameSite."
		base.Recommendation = "Keep it."
	}
	return base
}

// The original checks cookie attributes on the lowercased cookie string.
var (
	cookieSecureRe       = regexp.MustCompile(`;\s*secure(;|$)`)
	cookieHttpOnlyRe     = regexp.MustCompile(`;\s*httponly(;|$)`)
	cookieSameSiteRe     = regexp.MustCompile(`;\s*samesite=`)
	cookieSameSiteNoneRe = regexp.MustCompile(`;\s*samesite=none`)
)

// GradeHeaders grades a header set.
func GradeHeaders(set HeaderSet) Report {
	h := set.Headers
	get := func(name string) *string {
		if value, ok := h[name]; ok {
			return strPtr(value)
		}
		return nil
	}
	checks := []Check{
		cspCheck(get("content-security-policy"), get("content-security-policy-report-only")),
		hstsCheck(get("strict-transport-security"), set.HTTPS),
		xfoCheck(get("x-frame-options"), get("content-security-policy")),
		xctoCheck(get("x-content-type-options")),
		referrerCheck(get("referrer-policy")),
		permissionsCheck(get("permissions-policy")),
		coopCheck(get("cross-origin-opener-policy")),
		corpCheck(get("cross-origin-resource-policy")),
		xssCheck(get("x-xss-protection")),
		disclosureCheck("server", get("server")),
		disclosureCheck("x-powered-by", get("x-powered-by")),
		cookieCheck(set.SetCookie, set.HTTPS),
	}
	score := 0
	max := 0
	fails := 0
	for _, c := range checks {
		score += c.Points
		max += c.MaxPoints
		if c.Status == StatusFail {
			fails++
		}
	}
	pct := 0.0
	if max > 0 {
		pct = float64(score) / float64(max) * 100
	}
	grade := "F"
	switch {
	case pct >= 95 && fails == 0:
		grade = "A+"
	case pct >= 85 && fails == 0:
		grade = "A"
	case pct >= 70:
		grade = "B"
	case pct >= 55:
		grade = "C"
	case pct >= 40:
		grade = "D"
	}
	notes := []string{}
	if !set.HTTPS {
		notes = append(notes, "Fetched over plain HTTP: HSTS and Secure cookies cannot be assessed properly.")
	}
	if get("content-security-policy-report-only") != nil {
		notes = append(notes, "A report-only CSP is present; it collects reports but enforces nothing.")
	}
	return Report{Grade: grade, Score: score, MaxScore: max, Checks: checks, Notes: notes}
}

// ToHeaderSet normalises a caller-supplied header object.
func ToHeaderSet(headers map[string]jsval.Value, https bool) HeaderSet {
	out := map[string]string{}
	setCookie := []string{}
	// The original iterates Object.entries, keeping insertion order; Go maps
	// do not, but the resulting set is order-insensitive except for the
	// Set-Cookie list, which keeps the caller's order.
	for name, rawValue := range headers {
		lower := strings.ToLower(strings.TrimSpace(name))
		values := []string{}
		if arr, ok := rawValue.(*jsval.Arr); ok {
			for _, item := range arr.Items {
				if s, isStr := item.(string); isStr {
					values = append(values, s)
				}
			}
		} else if s, ok := rawValue.(string); ok {
			values = append(values, s)
		}
		if lower == "set-cookie" {
			setCookie = append(setCookie, values...)
			continue
		}
		out[lower] = strings.Join(values, ", ")
	}
	return HeaderSet{Headers: out, SetCookie: setCookie, HTTPS: https}
}

// SortedHeaderNames lists a header set's names, for deterministic tests.
func SortedHeaderNames(headers map[string]string) []string {
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// jsQuote quotes a string the way JSON.stringify does.
func jsQuote(s string) string {
	text, err := jsval.Stringify(s, 0)
	if err != nil {
		return `"` + s + `"`
	}
	return text
}
