package securityheaders

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
)

// Check is one graded header.
type Check struct {
	Header         string
	Status         string
	Value          string
	HasValue       bool
	Points         int
	MaxPoints      int
	Explanation    string
	Recommendation string
}

// Report is the grade of a header set.
type Report struct {
	Grade    string
	Score    int
	MaxScore int
	Checks   []Check
	Notes    []string
}

// GradedHeaders are the headers the report covers, in report order.
var GradedHeaders = []string{
	"content-security-policy",
	"strict-transport-security",
	"x-frame-options",
	"x-content-type-options",
	"referrer-policy",
	"permissions-policy",
	"cross-origin-opener-policy",
	"cross-origin-resource-policy",
	"x-xss-protection",
	"server",
	"x-powered-by",
	"set-cookie",
}

// HeaderDoc documents one header.
type HeaderDoc struct {
	Purpose     string
	Recommended string
	Reference   string
}

// HeaderDocs documents every graded header.
var HeaderDocs = map[string]HeaderDoc{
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

// HeaderSet is a normalised response header set.
type HeaderSet struct {
	// Headers maps lower-cased names to the joined value, in insertion order.
	Headers   []HeaderField
	SetCookie []string
	HTTPS     bool
}

// Get returns a header value, reporting whether it was present.
func (s HeaderSet) Get(name string) (string, bool) {
	for _, h := range s.Headers {
		if h.Name == name {
			return h.Value, true
		}
	}
	return "", false
}

var whitespaceRun = regexp.MustCompile(`\s+`)

// cspDirectives parses a policy into its directives, keeping the first of each.
func cspDirectives(value string) ([]string, map[string][]string) {
	order := []string{}
	directives := map[string][]string{}
	for _, part := range strings.Split(value, ";") {
		tokens := []string{}
		for _, token := range whitespaceRun.Split(strings.TrimSpace(part), -1) {
			if token != "" {
				tokens = append(tokens, token)
			}
		}
		if len(tokens) == 0 {
			continue
		}
		name := strings.ToLower(tokens[0])
		if _, ok := directives[name]; !ok {
			order = append(order, name)
			directives[name] = tokens[1:]
		}
	}
	return order, directives
}

func cspCheck(value string, hasValue bool, reportOnly string, hasReportOnly bool) Check {
	base := Check{Header: "content-security-policy", Value: value, HasValue: hasValue, MaxPoints: 25}
	if !hasValue || value == "" {
		base.Status = "fail"
		base.Points = 0
		if hasReportOnly && reportOnly != "" {
			base.Explanation = "Only a Content-Security-Policy-Report-Only header is set. Report-only policies are never enforced."
		} else {
			base.Explanation = "No Content-Security-Policy header. The browser will load scripts from any origin and inline scripts injected by an attacker will run."
		}
		base.Recommendation = "Add: " + HeaderDocs["content-security-policy"].Recommended
		return base
	}
	_, directives := cspDirectives(value)
	problems := []string{}
	points := 25
	scriptSrc, hasScriptSrc := directives["script-src"]
	if !hasScriptSrc {
		scriptSrc, hasScriptSrc = directives["default-src"]
	}
	_, hasDefaultSrc := directives["default-src"]
	_, hasScriptSrcDirective := directives["script-src"]
	if !hasDefaultSrc && !hasScriptSrcDirective {
		problems = append(problems, "neither default-src nor script-src is set, so script loading is unrestricted")
		points -= 15
	}
	if hasScriptSrc {
		hasNonceOrHash := false
		for _, source := range scriptSrc {
			if strings.HasPrefix(source, "'nonce-") || strings.HasPrefix(source, "'sha256-") ||
				strings.HasPrefix(source, "'sha384-") || strings.HasPrefix(source, "'sha512-") {
				hasNonceOrHash = true
				break
			}
		}
		if containsString(scriptSrc, "'unsafe-inline'") && !hasNonceOrHash {
			problems = append(problems, "script-src allows 'unsafe-inline' without a nonce or hash, which permits injected inline scripts")
			points -= 10
		}
		if containsString(scriptSrc, "'unsafe-eval'") {
			problems = append(problems, "script-src allows 'unsafe-eval'")
			points -= 5
		}
		bareScheme := false
		for _, source := range scriptSrc {
			if source == "https:" || source == "http:" {
				bareScheme = true
				break
			}
		}
		if containsString(scriptSrc, "*") || bareScheme {
			problems = append(problems, "script-src allows any host (* or a bare scheme)")
			points -= 10
		}
		if containsString(scriptSrc, "data:") {
			problems = append(problems, "script-src allows data: URIs")
			points -= 5
		}
	}
	if _, ok := directives["object-src"]; !ok && !containsString(directives["default-src"], "'none'") {
		problems = append(problems, "object-src is not set to 'none' (plugins such as Flash-style embeds can run scripts)")
		points -= 3
	}
	if _, ok := directives["base-uri"]; !ok {
		problems = append(problems, "base-uri is not set, so an injected <base> tag can redirect relative script URLs")
		points -= 3
	}
	if _, ok := directives["frame-ancestors"]; !ok {
		problems = append(problems, "frame-ancestors is not set, so clickjacking protection relies on X-Frame-Options alone")
		points -= 2
	}
	if points < 0 {
		points = 0
	}
	base.Points = points
	switch {
	case points == 25:
		base.Status = "pass"
	case points >= 12:
		base.Status = "warn"
	default:
		base.Status = "fail"
	}
	if len(problems) > 0 {
		base.Explanation = fmt.Sprintf("Policy present but: %s.", strings.Join(problems, "; "))
		base.Recommendation = "Tighten the policy. A strong baseline: " + HeaderDocs["content-security-policy"].Recommended
	} else {
		base.Explanation = "Policy present with restricted script sources, object-src, base-uri and frame-ancestors."
		base.Recommendation = "Keep it, and add a nonce-based script-src if you still rely on host allowlists."
	}
	return base
}

var (
	maxAgePattern     = regexp.MustCompile(`(?i)max-age\s*=\s*"?(\d+)`)
	includeSubDomains = regexp.MustCompile(`(?i)includeSubDomains`)
	preloadPattern    = regexp.MustCompile(`(?i)preload`)
)

func hstsCheck(value string, hasValue bool, https bool) Check {
	base := Check{Header: "strict-transport-security", Value: value, HasValue: hasValue, MaxPoints: 20}
	if !https {
		base.Status = "info"
		base.Points = 0
		base.Explanation = "The URL was fetched over plain HTTP; browsers ignore HSTS on HTTP responses."
		base.Recommendation = "Serve the site over HTTPS and send HSTS there."
		return base
	}
	if !hasValue || value == "" {
		base.Status = "fail"
		base.Points = 0
		base.Explanation = "No Strict-Transport-Security header, so a first visit over http:// can be downgraded."
		base.Recommendation = "Add: " + HeaderDocs["strict-transport-security"].Recommended
		return base
	}
	m := maxAgePattern.FindStringSubmatch(value)
	if m == nil {
		base.Status = "fail"
		base.Points = 0
		base.Explanation = "HSTS header has no valid max-age, so browsers ignore it."
		base.Recommendation = "Send: " + HeaderDocs["strict-transport-security"].Recommended
		return base
	}
	maxAge, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		base.Status = "fail"
		base.Points = 0
		base.Explanation = "HSTS header has no valid max-age, so browsers ignore it."
		base.Recommendation = "Send: " + HeaderDocs["strict-transport-security"].Recommended
		return base
	}
	if maxAge == 0 {
		base.Status = "fail"
		base.Points = 0
		base.Explanation = "max-age=0 clears the HSTS policy."
		base.Recommendation = "Set max-age to at least 31536000 (one year)."
		return base
	}
	points := 20
	notes := []string{}
	switch {
	case maxAge < 15552000:
		points -= 10
		notes = append(notes, fmt.Sprintf("max-age %s is under 180 days", jsval.NumberString(maxAge)))
	case maxAge < 31536000:
		points -= 4
		notes = append(notes, fmt.Sprintf("max-age %s is under one year", jsval.NumberString(maxAge)))
	}
	if !includeSubDomains.MatchString(value) {
		points -= 4
		notes = append(notes, "includeSubDomains is missing")
	}
	if !preloadPattern.MatchString(value) {
		notes = append(notes, "preload is missing (optional, needed for the browser preload list)")
	}
	mentionsMaxAge := false
	for _, note := range notes {
		if strings.Contains(note, "max-age") {
			mentionsMaxAge = true
			break
		}
	}
	base.Points = points
	if points == 20 || (points >= 16 && !mentionsMaxAge) {
		base.Status = "pass"
	} else {
		base.Status = "warn"
	}
	if len(notes) > 0 {
		base.Explanation = fmt.Sprintf("HSTS present with max-age %s. %s.", jsval.NumberString(maxAge), strings.Join(notes, "; "))
		base.Recommendation = "Send: " + HeaderDocs["strict-transport-security"].Recommended
	} else {
		base.Explanation = fmt.Sprintf("HSTS present with max-age %s, includeSubDomains and preload.", jsval.NumberString(maxAge))
		base.Recommendation = "Keep it."
	}
	return base
}

func xfoCheck(value string, hasValue bool, cspValue string, hasCSP bool) Check {
	base := Check{Header: "x-frame-options", Value: value, HasValue: hasValue, MaxPoints: 10}
	var frameAncestors []string
	hasFrameAncestors := false
	if hasCSP && cspValue != "" {
		_, directives := cspDirectives(cspValue)
		frameAncestors, hasFrameAncestors = directives["frame-ancestors"]
	}
	if !hasValue || value == "" {
		if hasFrameAncestors {
			base.Status = "pass"
			base.Points = 10
			base.Explanation = fmt.Sprintf("Absent, but CSP frame-ancestors (%s) covers modern browsers.", strings.Join(frameAncestors, " "))
			base.Recommendation = "Optionally add X-Frame-Options: DENY for older browsers."
			return base
		}
		base.Status = "fail"
		base.Points = 0
		base.Explanation = "No X-Frame-Options and no CSP frame-ancestors, so any site can frame this page (clickjacking)."
		base.Recommendation = "Add X-Frame-Options: DENY and CSP frame-ancestors 'none'."
		return base
	}
	v := strings.ToUpper(strings.TrimSpace(value))
	switch {
	case v == "DENY" || v == "SAMEORIGIN":
		base.Status = "pass"
		base.Points = 10
		base.Explanation = fmt.Sprintf("%s blocks framing by other origins.", v)
		base.Recommendation = "Keep it, and set CSP frame-ancestors as well."
	case strings.HasPrefix(v, "ALLOW-FROM"):
		base.Status = "warn"
		base.Points = 3
		base.Explanation = "ALLOW-FROM is obsolete and ignored by current browsers, which then apply no restriction."
		base.Recommendation = "Replace with CSP frame-ancestors listing the allowed origin."
	default:
		base.Status = "fail"
		base.Points = 0
		base.Explanation = fmt.Sprintf("Unrecognised value %s; browsers ignore invalid values.", jsval.Quote(value))
		base.Recommendation = "Use DENY or SAMEORIGIN."
	}
	return base
}

func xctoCheck(value string, hasValue bool) Check {
	base := Check{Header: "x-content-type-options", Value: value, HasValue: hasValue, MaxPoints: 10}
	switch {
	case !hasValue || value == "":
		base.Status = "fail"
		base.Points = 0
		base.Explanation = "Missing, so browsers may sniff content types and execute mislabelled files as scripts."
		base.Recommendation = "Add X-Content-Type-Options: nosniff."
	case strings.ToLower(strings.TrimSpace(value)) == "nosniff":
		base.Status = "pass"
		base.Points = 10
		base.Explanation = "nosniff is set."
		base.Recommendation = "Keep it."
	default:
		base.Status = "fail"
		base.Points = 0
		base.Explanation = fmt.Sprintf("Value %s is not nosniff and has no effect.", jsval.Quote(value))
		base.Recommendation = "Send exactly nosniff."
	}
	return base
}

func referrerCheck(value string, hasValue bool) Check {
	base := Check{Header: "referrer-policy", Value: value, HasValue: hasValue, MaxPoints: 10}
	if !hasValue || value == "" {
		base.Status = "warn"
		base.Points = 4
		base.Explanation = "Missing. Modern browsers default to strict-origin-when-cross-origin, older ones send the full URL cross-origin."
		base.Recommendation = "Add Referrer-Policy: strict-origin-when-cross-origin."
		return base
	}
	policies := strings.Split(strings.ToLower(value), ",")
	effective := strings.TrimSpace(policies[len(policies)-1])
	strong := []string{"no-referrer", "same-origin", "strict-origin", "strict-origin-when-cross-origin"}
	weak := []string{"no-referrer-when-downgrade", "origin", "origin-when-cross-origin"}
	switch {
	case containsString(strong, effective):
		base.Status = "pass"
		base.Points = 10
		base.Explanation = fmt.Sprintf("%s keeps paths and query strings from leaking cross-origin.", effective)
		base.Recommendation = "Keep it."
	case effective == "unsafe-url":
		base.Status = "fail"
		base.Points = 0
		base.Explanation = "unsafe-url sends the full URL, including query strings, to every destination over any protocol."
		base.Recommendation = "Use strict-origin-when-cross-origin."
	case containsString(weak, effective):
		base.Status = "warn"
		base.Points = 5
		base.Explanation = fmt.Sprintf("%s still leaks the origin or full URL in some cases.", effective)
		base.Recommendation = "Use strict-origin-when-cross-origin or no-referrer."
	default:
		base.Status = "warn"
		base.Points = 2
		base.Explanation = fmt.Sprintf("Unrecognised policy %s; browsers fall back to the default.", jsval.Quote(effective))
		base.Recommendation = "Use strict-origin-when-cross-origin."
	}
	return base
}

func permissionsCheck(value string, hasValue bool) Check {
	base := Check{Header: "permissions-policy", Value: value, HasValue: hasValue, MaxPoints: 5}
	if !hasValue || value == "" {
		base.Status = "warn"
		base.Points = 0
		base.Explanation = "Missing. Embedded frames and the page itself may request camera, microphone, geolocation and other features."
		base.Recommendation = "Add: " + HeaderDocs["permissions-policy"].Recommended
		return base
	}
	base.Status = "pass"
	base.Points = 5
	base.Explanation = fmt.Sprintf("Present with %d directive(s).", len(strings.Split(value, ",")))
	base.Recommendation = "Review that unused features are disabled with ()."
	return base
}

func coopCheck(value string, hasValue bool) Check {
	base := Check{Header: "cross-origin-opener-policy", Value: value, HasValue: hasValue, MaxPoints: 5}
	if !hasValue || value == "" {
		base.Status = "info"
		base.Points = 0
		base.Explanation = "Missing. Cross-origin pages that open this one keep a window reference (needed only for some OAuth popups)."
		base.Recommendation = "Add Cross-Origin-Opener-Policy: same-origin unless you rely on cross-origin window.opener."
		return base
	}
	v := strings.ToLower(strings.TrimSpace(value))
	if v == "same-origin" || v == "same-origin-allow-popups" || v == "noopener-allow-popups" {
		base.Status = "pass"
		base.Points = 5
		base.Explanation = fmt.Sprintf("%s isolates the browsing context group.", v)
		base.Recommendation = "Keep it."
		return base
	}
	base.Status = "info"
	base.Points = 1
	base.Explanation = fmt.Sprintf("%s provides no isolation.", v)
	base.Recommendation = "Use same-origin."
	return base
}

func corpCheck(value string, hasValue bool) Check {
	base := Check{Header: "cross-origin-resource-policy", Value: value, HasValue: hasValue, MaxPoints: 5}
	if !hasValue || value == "" {
		base.Status = "info"
		base.Points = 0
		base.Explanation = "Missing. Other origins can embed this resource in no-cors requests."
		base.Recommendation = "Add Cross-Origin-Resource-Policy: same-origin for private resources."
		return base
	}
	v := strings.ToLower(strings.TrimSpace(value))
	if v == "same-origin" || v == "same-site" {
		base.Status = "pass"
		base.Points = 5
		base.Explanation = fmt.Sprintf("%s blocks cross-origin no-cors reads.", v)
		base.Recommendation = "Keep it."
		return base
	}
	base.Status = "info"
	base.Points = 1
	base.Explanation = fmt.Sprintf("%s allows any origin to embed the resource (fine for public assets).", v)
	base.Recommendation = "Use same-origin for private resources."
	return base
}

func xssCheck(value string, hasValue bool) Check {
	base := Check{Header: "x-xss-protection", Value: value, HasValue: hasValue, MaxPoints: 0}
	if !hasValue || value == "" || strings.TrimSpace(value) == "0" {
		base.Status = "pass"
		base.Points = 0
		if hasValue && value != "" {
			base.Explanation = "Set to 0, which disables the legacy filter."
		} else {
			base.Explanation = "Absent, which is correct for modern browsers."
		}
		base.Recommendation = "Nothing to do."
		return base
	}
	base.Status = "warn"
	base.Points = 0
	base.Explanation = "The legacy XSS auditor is enabled. It is removed from current browsers and introduced information leaks in old ones."
	base.Recommendation = "Remove the header or send X-XSS-Protection: 0, and rely on CSP."
	return base
}

var versioned = regexp.MustCompile(`\d+\.\d+`)

func disclosureCheck(header, value string, hasValue bool) Check {
	base := Check{Header: header, Value: value, HasValue: hasValue, MaxPoints: 0}
	if !hasValue || value == "" {
		base.Status = "pass"
		base.Points = 0
		base.Explanation = "Absent."
		base.Recommendation = "Nothing to do."
		return base
	}
	if versioned.MatchString(value) {
		base.Status = "warn"
		base.Explanation = fmt.Sprintf("Discloses software and version (%s), which helps attackers select exploits.", value)
	} else {
		base.Status = "info"
		base.Explanation = fmt.Sprintf("Discloses software (%s) without a version.", value)
	}
	base.Points = 0
	if header == "server" {
		base.Recommendation = "Remove the version string or the header."
	} else {
		base.Recommendation = "Remove the header (for example app.disable('x-powered-by') in Express)."
	}
	return base
}

var (
	secureAttribute   = regexp.MustCompile(`;\s*secure(;|$)`)
	httpOnlyAttribute = regexp.MustCompile(`;\s*httponly(;|$)`)
	sameSiteAttribute = regexp.MustCompile(`;\s*samesite=`)
	sameSiteNone      = regexp.MustCompile(`;\s*samesite=none`)
)

func cookieCheck(cookies []string, https bool) Check {
	base := Check{Header: "set-cookie", MaxPoints: 10}
	if len(cookies) > 0 {
		names := make([]string, 0, len(cookies))
		for _, c := range cookies {
			names = append(names, strings.Split(c, ";")[0])
		}
		base.Value = strings.Join(names, ", ")
		base.HasValue = true
	}
	if len(cookies) == 0 {
		base.Status = "info"
		base.Points = 10
		base.Explanation = "No cookies set on this response."
		base.Recommendation = "Nothing to do."
		return base
	}
	problems := []string{}
	for _, c := range cookies {
		name := strings.TrimSpace(strings.Split(c, "=")[0])
		attrs := strings.ToLower(c)
		missing := []string{}
		if https && !secureAttribute.MatchString(attrs) {
			missing = append(missing, "Secure")
		}
		if !httpOnlyAttribute.MatchString(attrs) {
			missing = append(missing, "HttpOnly")
		}
		if !sameSiteAttribute.MatchString(attrs) {
			missing = append(missing, "SameSite")
		}
		if sameSiteNone.MatchString(attrs) && !secureAttribute.MatchString(attrs) {
			missing = append(missing, "Secure (required with SameSite=None)")
		}
		if len(missing) > 0 {
			problems = append(problems, fmt.Sprintf("%s lacks %s", name, strings.Join(missing, ", ")))
		}
	}
	points := 10 - len(problems)*4
	if points < 0 {
		points = 0
	}
	base.Points = points
	if len(problems) > 0 {
		base.Status = "warn"
		base.Explanation = fmt.Sprintf("%d cookie(s); %s.", len(cookies), strings.Join(problems, "; "))
		base.Recommendation = "Add Secure, HttpOnly and SameSite=Lax (or Strict) to session cookies; use the __Host- prefix to bind them to the host."
	} else {
		base.Status = "pass"
		base.Explanation = fmt.Sprintf("%d cookie(s) with Secure, HttpOnly and SameSite.", len(cookies))
		base.Recommendation = "Keep it."
	}
	return base
}

// GradeHeaders scores a header set.
func GradeHeaders(set HeaderSet) Report {
	csp, hasCSP := set.Get("content-security-policy")
	reportOnly, hasReportOnly := set.Get("content-security-policy-report-only")
	hsts, hasHSTS := set.Get("strict-transport-security")
	xfo, hasXFO := set.Get("x-frame-options")
	xcto, hasXCTO := set.Get("x-content-type-options")
	referrer, hasReferrer := set.Get("referrer-policy")
	permissions, hasPermissions := set.Get("permissions-policy")
	coop, hasCOOP := set.Get("cross-origin-opener-policy")
	corp, hasCORP := set.Get("cross-origin-resource-policy")
	xss, hasXSS := set.Get("x-xss-protection")
	server, hasServer := set.Get("server")
	poweredBy, hasPoweredBy := set.Get("x-powered-by")

	checks := []Check{
		cspCheck(csp, hasCSP, reportOnly, hasReportOnly),
		hstsCheck(hsts, hasHSTS, set.HTTPS),
		xfoCheck(xfo, hasXFO, csp, hasCSP),
		xctoCheck(xcto, hasXCTO),
		referrerCheck(referrer, hasReferrer),
		permissionsCheck(permissions, hasPermissions),
		coopCheck(coop, hasCOOP),
		corpCheck(corp, hasCORP),
		xssCheck(xss, hasXSS),
		disclosureCheck("server", server, hasServer),
		disclosureCheck("x-powered-by", poweredBy, hasPoweredBy),
		cookieCheck(set.SetCookie, set.HTTPS),
	}
	score, max, fails := 0, 0, 0
	for _, c := range checks {
		score += c.Points
		max += c.MaxPoints
		if c.Status == "fail" {
			fails++
		}
	}
	percent := 0.0
	if max != 0 {
		percent = float64(score) / float64(max) * 100
	}
	grade := "F"
	switch {
	case percent >= 95 && fails == 0:
		grade = "A+"
	case percent >= 85 && fails == 0:
		grade = "A"
	case percent >= 70:
		grade = "B"
	case percent >= 55:
		grade = "C"
	case percent >= 40:
		grade = "D"
	}
	notes := []string{}
	if !set.HTTPS {
		notes = append(notes, "Fetched over plain HTTP: HSTS and Secure cookies cannot be assessed properly.")
	}
	if hasReportOnly && reportOnly != "" {
		notes = append(notes, "A report-only CSP is present; it collects reports but enforces nothing.")
	}
	return Report{Grade: grade, Score: score, MaxScore: max, Checks: checks, Notes: notes}
}

// ToHeaderSet normalises a caller-supplied header object: lower-cased names, joined values
// and Set-Cookie split out.
func ToHeaderSet(headers jsval.Value, https bool) HeaderSet {
	set := HeaderSet{HTTPS: https, SetCookie: []string{}}
	for _, rawName := range headers.Keys() {
		name := strings.ToLower(strings.TrimSpace(rawName))
		raw := headers.Get(rawName)
		values := []string{}
		if raw.IsArray() {
			for _, item := range raw.Items() {
				values = append(values, item.Str())
			}
		} else {
			values = append(values, raw.Str())
		}
		if name == "set-cookie" {
			set.SetCookie = append(set.SetCookie, values...)
			continue
		}
		joined := strings.Join(values, ", ")
		replaced := false
		for i := range set.Headers {
			if set.Headers[i].Name == name {
				set.Headers[i].Value = joined
				replaced = true
				break
			}
		}
		if !replaced {
			set.Headers = append(set.Headers, HeaderField{Name: name, Value: joined})
		}
	}
	return set
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
