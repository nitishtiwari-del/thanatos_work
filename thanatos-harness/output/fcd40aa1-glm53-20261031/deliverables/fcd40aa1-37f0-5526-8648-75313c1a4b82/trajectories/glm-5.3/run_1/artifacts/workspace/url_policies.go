package sanitizer

import (
	"strings"
	"unicode/utf8"
)

// A standardURLAttributePolicy is a URL checker optimized to avoid object
// allocation for the common case: http, https, mailto.
type standardURLAttributePolicy struct{}

// StandardURLAttributePolicy is the instance of the standard URL checker.
var standardURLAttributePolicyInstance = standardURLAttributePolicy{}

func (standardURLAttributePolicy) Apply(elementName, attributeName, value string) (string, bool) {
	url := stripHTMLSpaces(value)

protocolLoop:
	for i, n := 0, len(url); i < n; i++ {
		switch url[i] {
		case '/', '#', '?': // No protocol.
			break protocolLoop
		case ':':
			switch i {
			case 4:
				if !regionMatchesIgnoreCase("http", 0, url, 0, 4) {
					return "", false
				}
			case 5:
				if !regionMatchesIgnoreCase("https", 0, url, 0, 5) {
					return "", false
				}
			case 6:
				if !regionMatchesIgnoreCase("mailto", 0, url, 0, 6) {
					return "", false
				}
			default:
				return "", false
			}
			break protocolLoop
		}
	}
	return normalizeURI(url), true
}

// A filterURLByProtocolAttributePolicy is an attribute policy for attributes
// whose values are URLs that requires that the value have no protocol or have
// an allowed protocol.
//
// URLs with protocols must match the protocol set the policy holds.  URLs
// without protocols but which specify an origin different from the containing
// page (e.g. //example.org, including the equivalent slash and backslash
// spellings browsers recognize) are only allowed if the policy allows both
// http and https, which are normally used to serve HTML.  Same-origin URLs,
// URLs without any protocol or authority part are always allowed.
//
// This policy assumes that URLs are either hierarchical, or are opaque, but do
// not look like they contain an authority portion.
type filterURLByProtocolAttributePolicy struct {
	protocols map[string]bool
}

// NewFilterURLByProtocolAttributePolicy returns a policy that allows the given
// protocols, which must be lower-case and carry no trailing colon.
func NewFilterURLByProtocolAttributePolicy(protocols []string) *filterURLByProtocolAttributePolicy {
	set := make(map[string]bool, len(protocols))
	for _, protocol := range protocols {
		set[protocol] = true
	}
	return &filterURLByProtocolAttributePolicy{protocols: set}
}

func (p *filterURLByProtocolAttributePolicy) Apply(
	elementName, attributeName, value string) (string, bool) {
	url := stripHTMLSpaces(value)
	// When resolving against an HTTP(S) page, browsers treat backslashes as
	// slashes.  Each of these pairs introduces an authority: //, /\, \/, \\.
	if len(url) >= 2 &&
		isURLSlash(url[0]) && isURLSlash(url[1]) &&
		!p.allowProtocolRelativeURLs() {
		return "", false
	}
protocolLoop:
	for i, n := 0, len(url); i < n; i++ {
		switch url[i] {
		case '/', '#', '?': // No protocol.
			break protocolLoop
		case ':':
			protocol := toLower(url[:i])
			if !p.protocols[protocol] {
				return "", false
			}
			break protocolLoop
		}
	}
	return normalizeURI(url), true
}

func isURLSlash(ch byte) bool {
	return ch == '/' || ch == '\\'
}

func (p *filterURLByProtocolAttributePolicy) allowProtocolRelativeURLs() bool {
	return p.protocols["http"] && p.protocols["https"]
}

// Equal reports whether o allows the same protocols.
func (p *filterURLByProtocolAttributePolicy) Equal(o AttributePolicy) bool {
	other, ok := o.(*filterURLByProtocolAttributePolicy)
	if !ok {
		return false
	}
	if len(p.protocols) != len(other.protocols) {
		return false
	}
	for protocol, allowed := range p.protocols {
		if !other.protocols[protocol] || !allowed {
			return false
		}
	}
	return true
}

// controlReplacements are the percent-encodings for control characters.
var controlReplacements = [33]string{
	"", "%01", "%02", "%03", "%04", "%05", "%06", "%07",
	"%08", "%09", "%0a", "%0b", "%0c", "%0d", "%0e", "%0f",
	"%10", "%11", "%12", "%13", "%14", "%15", "%16", "%17",
	"%18", "%19", "%1a", "%1b", "%1c", "%1d", "%1e", "%1f",
	"%20",
}

// normalizeURI percent encodes anything that looks like a colon, or a
// parenthesis.
func normalizeURI(s string) string {
	n := len(s)
	colonsIrrelevant := false
	for i := 0; i < n; {
		ch, size := charAt2(s, i)
		switch ch {
		case '/', '#', '?', ':':
			colonsIrrelevant = true
		case '(', ')', '{', '}':
			return normalizeURIFrom(s, i, colonsIrrelevant)
		case 0x0589, 0x05c3, 0x2236, 0xff1a:
			if !colonsIrrelevant {
				return normalizeURIFrom(s, i, false)
			}
		default:
			if ch <= 0x20 {
				return normalizeURIFrom(s, i, false)
			}
		}
		i += size
	}
	return s
}

// normalizeURIFrom returns s with the characters that could change the meaning
// of the URL percent-encoded, starting at start.
func normalizeURIFrom(s string, start int, colonsIrrelevant bool) string {
	n := len(s)
	var sb strings.Builder
	sb.Grow(n + 16)
	pos := 0
	for i := start; i < n; {
		ch, size := charAt2(s, i)
		repl := ""
		switch ch {
		case '(':
			repl = "%28"
		case ')':
			repl = "%29"
		case '{':
			repl = "%7b"
		case '}':
			repl = "%7d"
		default:
			if ch >= 0x100 && !colonsIrrelevant {
				// Other colon like characters.
				switch ch {
				case 0x0589:
					repl = "%d6%89"
				case 0x05c3:
					repl = "%d7%83"
				case 0x2236:
					repl = "%e2%88%b6"
				case 0xff1a:
					repl = "%ef%bc%9a"
				}
			} else if ch <= 0x20 {
				repl = controlReplacements[ch]
			}
		}
		if repl != "" {
			sb.WriteString(s[pos:i])
			sb.WriteString(repl)
			pos = i + size
		}
		i += size
	}
	sb.WriteString(s[pos:n])
	return sb.String()
}

// A urlProtocolGuard is the guard the policy builder puts on every URL
// attribute it allows, which lets a value through only if it names no protocol
// or names one the builder allowed via AllowURLProtocols.
//
// A builder that allowed no protocol installs urlProtocolGuardNone, which
// rejects every URL that names a protocol.  That is a default, not an
// allowlist, and the difference shows when two factories are combined by
// PolicyFactory.and: the default yields to the other factory's allowlist,
// whereas two allowlists intersect, as policies on the same attribute always
// do.  So a factory that never mentioned protocols leaves the links of one that
// did alone, while two factories that each allowed some protocols together allow
// only those both allowed.  The default yields only to another guard.  It never
// yields to a policy an author attached with matching, so a builder that
// allowed no protocol rejects every absolute URL on its own, however its
// author-supplied policies are written.
//
// AllowOnlyRelativeURLs installs urlProtocolGuardRelativeOnly, whose explicit
// empty allowlist does not yield.  Two nonempty allowlists with nothing in
// common also join to an explicit empty allowlist.  On its own either behaves
// like the default, but neither is one, so the same factories combined in any
// grouping allow the same URLs.
type urlProtocolGuard struct {
	// allowlist is the protocols allowed, or nil for the default guard.
	allowlist map[string]bool
	// hasAllowlist distinguishes an explicit empty allowlist from the default.
	hasAllowlist bool
	delegate     AttributePolicy
}

// standardProtocols are the protocols the standard URL policy allows.
var standardProtocols = map[string]bool{"http": true, "https": true, "mailto": true}

// urlProtocolGuardNone is the guard for a builder that allowed no protocol.
var urlProtocolGuardNone = &urlProtocolGuard{}

// urlProtocolGuardRelativeOnly is the explicit empty allowlist for a
// relative-only builder.
var urlProtocolGuardRelativeOnly = &urlProtocolGuard{hasAllowlist: true}

// urlProtocolGuardForProtocols returns the guard that enforces the given
// allowlist, or the default guard if it is empty.
func urlProtocolGuardForProtocols(protocols map[string]bool) *urlProtocolGuard {
	if len(protocols) == 0 {
		return urlProtocolGuardNone
	}
	return newURLProtocolGuard(protocols)
}

func newURLProtocolGuard(allowlist map[string]bool) *urlProtocolGuard {
	own := make(map[string]bool, len(allowlist))
	for protocol, allowed := range allowlist {
		if allowed {
			own[protocol] = true
		}
	}
	guard := &urlProtocolGuard{allowlist: own, hasAllowlist: true}
	// The standard set has a checker that allocates nothing per URL.
	if protocolSetsEqual(own, standardProtocols) {
		guard.delegate = standardURLAttributePolicyInstance
	} else {
		guard.delegate = NewFilterURLByProtocolAttributePolicy(protocolSetKeys(own))
	}
	return guard
}

func (p *urlProtocolGuard) Apply(elementName, attributeName, value string) (string, bool) {
	if p.delegate == nil {
		// The default guard and the relative-only guard allow the same values as
		// a policy that allows no protocol: relative URLs only.
		return noProtocolURLPolicy.Apply(elementName, attributeName, value)
	}
	return p.delegate.Apply(elementName, attributeName, value)
}

// noProtocolURLPolicy is the checker for a guard with an empty allowlist.
var noProtocolURLPolicy = NewFilterURLByProtocolAttributePolicy(nil)

func protocolSetsEqual(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for protocol, allowed := range a {
		if !b[protocol] || !allowed {
			return false
		}
	}
	return true
}

func protocolSetKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for protocol := range set {
		keys = append(keys, protocol)
	}
	sortStrings(keys)
	return keys
}

// attributeJoinStrategy groups this guard with the other URL protocol guards.
func (p *urlProtocolGuard) attributeJoinStrategy() attributePolicyJoinStrategy {
	return urlProtocolGuardJoinStrategy{}
}

// Equal reports whether o guards the same allowlist.
func (p *urlProtocolGuard) Equal(o AttributePolicy) bool {
	other, ok := o.(*urlProtocolGuard)
	if !ok {
		return false
	}
	if p.hasAllowlist != other.hasAllowlist {
		return false
	}
	return protocolSetsEqual(p.allowlist, other.allowlist)
}

// urlProtocolGuardJoinStrategy intersects the allowlists being joined; the
// default guard yields.
type urlProtocolGuardJoinStrategy struct{}

func (urlProtocolGuardJoinStrategy) joinAttributePolicies(
	toJoin []joinableAttributePolicy) joinableAttributePolicy {
	var allowed map[string]bool
	for _, p := range toJoin {
		guard := p.(*urlProtocolGuard)
		if !guard.hasAllowlist {
			continue
		}
		if allowed == nil {
			allowed = make(map[string]bool, len(guard.allowlist))
			for protocol := range guard.allowlist {
				allowed[protocol] = true
			}
		} else {
			for protocol := range allowed {
				if !guard.allowlist[protocol] {
					delete(allowed, protocol)
				}
			}
		}
	}
	if allowed == nil {
		return urlProtocolGuardNone
	}
	return newURLProtocolGuard(allowed)
}

// A srcsetAttributePolicy applies a URL policy to all URLs in a srcset
// attribute value.
//
// https://html.spec.whatwg.org/multipage/images.html#srcset-attributes
// explains srcset for images and other media content.
//
// There is a pending draft to use it on <script> to allow loading scripts
// compatible with different versions of JS.
//
// The general form of srcset is
//
//	srcset ::== space* srcplus ([,] space* srcplus)*
//	# Additionally, the URL may not start or end with a comma
//	srcplus ::== URL (space+ metadata)?
//	metadata ::== FLOAT [a-z]?
//
// This policy applies the given attribute policy to URLs and emits metadata as
// given, but normalizing spaces.
type srcsetAttributePolicy struct {
	srcPolicy AttributePolicy
}

func newSrcsetAttributePolicy(srcPolicy AttributePolicy) *srcsetAttributePolicy {
	return &srcsetAttributePolicy{srcPolicy: srcPolicy}
}

func (p *srcsetAttributePolicy) Apply(elementName, attributeName, value string) (string, bool) {
	var sb strings.Builder

	i, n := 0, len(value)
	// Skip spaces.
	for i < n && isHTMLSpace(rune(value[i])) {
		i++
	}

	for i < n {
		// Find URL end.
		urlStart := i
		for i < n && !isHTMLSpace(rune(value[i])) {
			i++
		}
		urlEnd := i
		// Find metadata end.
		for i < n && isHTMLSpace(rune(value[i])) {
			i++
		}
		metadataStart := i
		if urlEnd < i { // Space required before metadata.
			floatEnd := skipValidFloatingPointNumber(value, i)
			if floatEnd >= 0 {
				i = floatEnd
				if i < n {
					// Skip over width specifier 'w', or pixel density specifier
					// 'x'.  We make this optional to support the <script srcset>
					// proposal.
					ch := rune(value[i]) | 32
					if 'a' <= ch && ch <= 'z' {
						i++
					}
				}
			}
		}
		metadataEnd := i

		if urlStart < urlEnd {
			if value[urlStart] == ',' || value[urlEnd-1] == ',' {
				// These introduce lexical ambiguity and are called out in the
				// spec.
				return "", false
			}
			okURL, ok := p.srcPolicy.Apply(elementName, "src", value[urlStart:urlEnd])
			if ok && okURL != "" {
				if sb.Len() != 0 {
					sb.WriteString(" , ")
				}
				sb.WriteString(strings.ReplaceAll(okURL, ",", "%2c"))
				if metadataStart < metadataEnd {
					sb.WriteString(" ")
					sb.WriteString(value[metadataStart:metadataEnd])
				}
			}
		}
		// Skip space before comma.
		for i < n && isHTMLSpace(rune(value[i])) {
			i++
		}
		if i == n || value[i] != ',' {
			break
		}
		i++
		for i < n && isHTMLSpace(rune(value[i])) {
			i++
		}
	}

	if i < n || sb.Len() == 0 { // Unexpected trailing content, or no URLs found.
		return "", false
	}
	return sb.String(), true
}

// Equal reports whether o applies the same policy to each URL.
func (p *srcsetAttributePolicy) Equal(o AttributePolicy) bool {
	other, ok := o.(*srcsetAttributePolicy)
	return ok && attributePolicyEqual(p.srcPolicy, other.srcPolicy)
}

// attributeJoinStrategy groups this policy with the other srcset policies.
func (p *srcsetAttributePolicy) attributeJoinStrategy() attributePolicyJoinStrategy {
	return srcsetJoinStrategy{}
}

// srcsetJoinStrategy joins srcset policies by joining the policies they apply to
// each URL, so that the URL protocol guards inside them meet and join as they do
// on src: a builder that allowed no protocol yields to one that did, and two
// allowlists intersect.
type srcsetJoinStrategy struct{}

func (srcsetJoinStrategy) joinAttributePolicies(
	toJoin []joinableAttributePolicy) joinableAttributePolicy {
	srcPolicies := make([]AttributePolicy, 0, len(toJoin))
	for _, p := range toJoin {
		srcPolicies = append(srcPolicies, p.(*srcsetAttributePolicy).srcPolicy)
	}
	return newSrcsetAttributePolicy(JoinAttributePolicies(srcPolicies...))
}

// charAt2 returns the code point at byte offset i in s, and its byte length.
func charAt2(s string, i int) (rune, int) {
	r, size := utf8.DecodeRuneInString(s[i:])
	return r, size
}
