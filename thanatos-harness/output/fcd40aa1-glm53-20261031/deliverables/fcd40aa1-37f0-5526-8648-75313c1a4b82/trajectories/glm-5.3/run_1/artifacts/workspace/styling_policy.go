package sanitizer

// A stylingPolicy is an HTML sanitizer policy that tries to preserve simple CSS
// by allowlisting property values and splitting combo properties into multiple
// more specific ones to reduce the attack surface.
type stylingPolicy struct {
	cssSchema   *CssSchema
	urlRewriter cssURLRewriter
}

// cssHexDigitChars is the lower-case hexadecimal digits, for percent-encoding.
const cssHexDigitChars = "0123456789abcdef"

// cssMaxURLLength is the longest url(...) kept in a style attribute; longer ones
// are dropped along with the property that contains them.
//
// A length limit keeps downstream code that has bounds of its own out of
// trouble, so a sanitizer is a reasonable place to impose one.  It applies to
// CSS only -- URLs in href and src are not capped.  The original 1024 predates
// the widespread use of data: URLs for images, which is what made the cap
// visible.  See #187.
const cssMaxURLLength = 2048

// newStylingPolicy returns a policy that sanitizes style attribute values
// against the schema, dropping every url(...) value it contains.
func newStylingPolicy(cssSchema *CssSchema, urlRewriter func(string) string) *stylingPolicy {
	return &stylingPolicy{cssSchema: cssSchema,
		urlRewriter: cssURLRewriter{policy: &cssURLRewriterPolicy{rewriter: urlRewriter}}}
}

// newStylingPolicyWithURLRewriter returns a policy that sanitizes style
// attribute values against the schema, handing the content of each url(...)
// value to urlRewriter, which returns the URL to use or the empty string to
// drop it.
func newStylingPolicyWithURLRewriter(
	cssSchema *CssSchema, urlRewriter func(string) string) *stylingPolicy {
	return newStylingPolicy(cssSchema, urlRewriter)
}

func (p *stylingPolicy) Apply(elementName, attributeName, value string) (string, bool) {
	return p.sanitizeCSSProperties(value)
}

// attributeJoinStrategy groups this policy with the other styling policies.
func (p *stylingPolicy) attributeJoinStrategy() attributePolicyJoinStrategy {
	return stylingPolicyJoinStrategy{}
}

// Equal reports whether o sanitizes the same schema with the same URL rewriter.
//
// The url rewriter takes part in equality because joining groups policies
// first: two styling policies that share a schema but vet URLs differently must
// both survive to be joined, or one rewriter would be dropped silently.
func (p *stylingPolicy) Equal(o AttributePolicy) bool {
	other, ok := o.(*stylingPolicy)
	if !ok {
		return false
	}
	// The original compared schemas by reference, which a pointer records here.
	return p.cssSchema == other.cssSchema && p.urlRewriter.Equal(other.urlRewriter)
}

// sanitizeCSSProperties lossily filters CSS properties, allowing textual styling
// that affects layout, but not allowing breaking out of a clipping region,
// absolute positioning, image loading, tab index changes, or code execution.
func (p *stylingPolicy) sanitizeCSSProperties(style string) (string, bool) {
	var s cssSanitizer
	s.policy = p
	parsePropertyGroup(style, &s)
	if len(s.sanitizedCSS) == 0 {
		return "", false
	}
	return string(s.sanitizedCSS), true
}

// A cssSanitizer is the property handler that builds the sanitized CSS for one
// style attribute.
type cssSanitizer struct {
	policy         *stylingPolicy
	CssProperty    *CssProperty
	cssProperties  []*CssProperty
	propertyStart  int
	hasTokens      bool
	inQuotedIdents bool
	lastToken      string
	sanitizedCSS   []byte
}

// emitToken writes one token, separated from what came before.
func (s *cssSanitizer) emitToken(token string) {
	s.closeQuotedIdents()
	if s.hasTokens {
		s.sanitizedCSS = append(s.sanitizedCSS, ' ')
	}
	s.sanitizedCSS = append(s.sanitizedCSS, token...)
	s.hasTokens = true
}

func (s *cssSanitizer) closeQuotedIdents() {
	if s.inQuotedIdents {
		s.sanitizedCSS = append(s.sanitizedCSS, '\'')
		s.inQuotedIdents = false
	}
}

func (s *cssSanitizer) sanitizeAndAppendURL(urlContent string) {
	if len(urlContent) < cssMaxURLLength {
		rewrittenURL, ok := s.policy.urlRewriter.rewrite(urlContent)
		if ok && rewrittenURL != "" {
			if s.hasTokens {
				s.sanitizedCSS = append(s.sanitizedCSS, ' ')
			}
			s.sanitizedCSS = append(s.sanitizedCSS, "url('"...)
			s.appendCSSURLContent(rewrittenURL)
			s.sanitizedCSS = append(s.sanitizedCSS, "')"...)
			s.hasTokens = true
		}
	}
}

func (s *cssSanitizer) appendCSSURLContent(url string) {
	// The URL rewriter may return characters that end or escape the CSS string.
	// Encode them after rewriting, before adding the delimiters.
	for i, n := 0, len(url); i < n; i++ {
		ch := url[i]
		if ch == '\'' || ch == '\\' || ch <= 0x20 || ch == 0x7f {
			s.sanitizedCSS = append(s.sanitizedCSS, '%',
				cssHexDigitChars[ch>>4&0xf], cssHexDigitChars[ch&0xf])
		} else {
			s.sanitizedCSS = append(s.sanitizedCSS, ch)
		}
	}
}

func (s *cssSanitizer) url(token string) {
	s.closeQuotedIdents()
	if s.CssProperty.bits&bitURL != 0 {
		// Strip the url(' prefix and the ') suffix the lexer wrote.
		urlContent := cssContent(stripHTMLSpaces(token[4 : len(token)-1]))
		s.sanitizeAndAppendURL(urlContent)
	}
	s.lastToken = token
}

func (s *cssSanitizer) startProperty(propertyName string) {
	s.cssProperties = s.cssProperties[:0]
	s.CssProperty = s.policy.cssSchema.forKey(propertyName)
	s.hasTokens = false
	s.propertyStart = len(s.sanitizedCSS)
	if len(s.sanitizedCSS) != 0 {
		s.sanitizedCSS = append(s.sanitizedCSS, ';')
	}
	s.sanitizedCSS = append(s.sanitizedCSS, propertyName...)
	s.sanitizedCSS = append(s.sanitizedCSS, ':')
}

func (s *cssSanitizer) startFunction(uncanonToken string) {
	s.closeQuotedIdents()
	s.cssProperties = append(s.cssProperties, s.CssProperty)
	token := toLower(uncanonToken)
	key, ok := s.CssProperty.fnKeys[token]
	if ok {
		s.CssProperty = s.policy.cssSchema.forKey(key)
	} else {
		s.CssProperty = cssDisallowed
	}
	if s.CssProperty != cssDisallowed {
		s.emitToken(token)
	}
	s.lastToken = token
}

func (s *cssSanitizer) quotedString(token string) {
	s.closeQuotedIdents()
	// The contents of a quoted string could be treated as
	// 1. a run of space-separated words, as in a font family name,
	// 2. as a URL,
	// 3. as plain text content as in a list-item bullet,
	// 4. or it could be ambiguous as when multiple bits are set.
	meaning := s.CssProperty.bits & (bitUnreservedWord | bitURL)
	if meaning&(meaning-1) == 0 { // meaning is unambiguous
		if meaning == bitUnreservedWord && len(token) > 2 &&
			isSafeQuotedIdentifier(token[1:len(token)-1]) {
			// Emit as written: a font name is a name, not a keyword, so its
			// case matters to the reader even though CSS matches it
			// case-insensitively.
			s.emitToken(token)
		} else if meaning == bitURL {
			// convert to a URL token and hand-off to the appropriate method
			s.sanitizeAndAppendURL(cssContent(token))
		}
	}
	s.lastToken = token
}

func (s *cssSanitizer) quantity(token string) {
	test := bitQuantity
	if hasPrefix(token, "-") {
		test = bitNegative
	}
	if s.CssProperty.bits&test != 0 ||
		// font-weight uses 100, 200, 300, etc.
		s.CssProperty.literals[token] {
		s.emitToken(token)
	}
	s.lastToken = token
}

func (s *cssSanitizer) punctuation(token string) {
	s.closeQuotedIdents()
	if s.CssProperty.literals[token] {
		s.emitToken(token)
	}
	s.lastToken = token
}

// identToString is the bits a bare name may carry to become a quoted string.
const identToString = bitUnreservedWord | bitString

func (s *cssSanitizer) identifier(uncanonToken string) {
	token := toLower(uncanonToken)
	if s.lastToken == "!" && token == "important" {
		s.emitToken("!important")
	} else if s.CssProperty.literals[token] {
		s.emitToken(token)
	} else if s.CssProperty.bits&identToString == identToString &&
		isSafeQuotedIdentifier(uncanonToken) {
		// Same test as the quoted path.  This path had none at all, so a bare
		// name could carry a format character -- a bidi override, say -- into
		// the output, and a name the quoted path would reject survived one pass
		// and vanished on the next.
		if !s.inQuotedIdents {
			s.inQuotedIdents = true
			if s.hasTokens {
				s.sanitizedCSS = append(s.sanitizedCSS, ' ')
			}
			s.sanitizedCSS = append(s.sanitizedCSS, '\'')
			s.hasTokens = true
		} else {
			s.sanitizedCSS = append(s.sanitizedCSS, ' ')
		}
		// As above: emit the name as the author wrote it.  Matching against the
		// schema is case-insensitive, but the output is a name.
		s.sanitizedCSS = append(s.sanitizedCSS, uncanonToken...)
	}
	s.lastToken = token
}

func (s *cssSanitizer) hash(token string) {
	s.closeQuotedIdents()
	if s.CssProperty.bits&bitHashValue != 0 {
		s.emitToken(toLower(token))
	}
	s.lastToken = token
}

func (s *cssSanitizer) endProperty() {
	if !s.hasTokens {
		s.sanitizedCSS = s.sanitizedCSS[:s.propertyStart]
	} else {
		s.closeQuotedIdents()
	}
	s.lastToken = ""
}

func (s *cssSanitizer) endFunction(token string) {
	if s.CssProperty != cssDisallowed {
		s.emitToken(")")
	}
	s.CssProperty = s.cssProperties[len(s.cssProperties)-1]
	s.cssProperties = s.cssProperties[:len(s.cssProperties)-1]
	s.lastToken = ")"
}

// isSafeQuotedIdentifier reports whether the range of a quoted token can be
// re-emitted between single quotes without any further escaping.
//
// This is deliberately a small set.  The CSS lexer normalizes a string's
// contents, so a quote or a backslash reaches here already escaped -- 'it\27s',
// 'a\5c b' -- and re-emitting an escape verbatim would mean reasoning about
// escape parity to be sure the closing quote is still the closing quote.
// Rejecting the backslash outright avoids that question entirely, at the cost of
// dropping the rare font name that needs one.
//
// What it does allow is a letter or digit from the basic multilingual plane, a
// space, and the hyphen, underscore and period that appear in names like
// Foo_Bar and Helvetica Neue LT Std.55 Roman.  The underscore matters in practice
// because Word emits font names containing one, and because the unquoted path
// already accepted it -- so a name would survive sanitization once and be
// dropped on the way back in.
//
// That covers Latin, Cyrillic, Greek, Han, Hangul, kana and the base letters of
// the Arabic, Hebrew, Devanagari and Thai scripts.  It does not cover a name
// carrying a combining mark -- a Devanagari matra, an Arabic diacritic, Hebrew
// niqqud, a Thai vowel sign -- nor one containing a character outside the basic
// multilingual plane, such as a CJK extension B ideograph.  Those never reach
// this method: the CSS lexer excludes them from a token before the policy sees
// it, and has always done so.  So this test is defence in depth for non-ASCII
// rather than the decisive gate, and relaxing it alone would not make such a
// name work.
func isSafeQuotedIdentifier(token string) bool {
	for _, ch := range token {
		if ch <= 0x20 {
			if ch != '\t' && ch != ' ' {
				return false
			}
		} else if ch < 0x80 {
			chLower := ch | 32
			if !(('0' <= chLower && chLower <= '9') ||
				('a' <= chLower && chLower <= 'z') ||
				'-' == ch || '_' == ch || '.' == ch) {
				return false
			}
		} else if !isLetterOrDigit(ch) {
			// Non-ASCII font names are ordinary -- CJK families, for instance
			// -- but only letters and digits, so that a format character such
			// as a bidi override cannot ride along.  Note this reads one
			// character at a time, so it also rejects a supplementary code
			// point; nothing reaches here with one today, because the lexer has
			// already excluded it, but a lexer that stopped doing so would need
			// this to read whole characters.
			return false
		}
	}
	return true
}

// isLetterOrDigit reports whether the character is a letter or digit per the
// Unicode tables, as the original's Character.isLetterOrDigit did.
func isLetterOrDigit(ch rune) bool {
	// Character.isLetterOrDigit reads one UTF-16 code unit, so a character
	// outside the basic multilingual plane, which it sees as two surrogates, is
	// neither a letter nor a digit to it.
	return ch < 0x10000 && (unicodeIsLetter(ch) || unicodeIsDigit(ch))
}

// stylingPolicyJoinStrategy narrows the schemas of the policies it joins and
// joins their URL rewriters as attribute policies.
type stylingPolicyJoinStrategy struct{}

func (stylingPolicyJoinStrategy) joinAttributePolicies(
	toJoin []joinableAttributePolicy) joinableAttributePolicy {
	var cssSchema *CssSchema
	var urlPolicies []AttributePolicy
	for _, p := range toJoin {
		sp := p.(*stylingPolicy)
		// Joining narrows: a value has to satisfy every policy being joined,
		// which is how every other joined attribute policy behaves and what
		// PolicyFactory.and promises.  Unioning here let a.and(b) allow
		// properties that neither a nor b allowed on its own.
		if cssSchema == nil {
			cssSchema = sp.cssSchema
		} else {
			joined, err := intersectCSSSchemas(cssSchema, sp.cssSchema)
			if err != nil {
				panic(err)
			}
			cssSchema = joined
		}
		urlPolicies = append(urlPolicies, sp.urlRewriter.toAttributePolicy())
	}
	// The rewriters are joined as attribute policies rather than composed as
	// functions so that the URL protocol guards the builder put in them meet and
	// join as they do on href: a builder that allowed no protocol yields to one
	// that did, and two allowlists intersect.  A URL still has to satisfy every
	// rewriter, in the order they were joined.
	joined := JoinAttributePolicies(urlPolicies...)
	rewriter := cssURLRewriter{policy: joined}
	return &stylingPolicy{cssSchema: cssSchema, urlRewriter: rewriter}
}

// A cssURLRewriter is how the builder vets the URLs in a style attribute: it
// applies an attribute policy, which is the join of the one given to
// allowUrlsInStyles and the protocol guard.  Keeping the policy reachable,
// rather than closing over it, lets the join strategy join rewriters as
// attribute policies.
type cssURLRewriter struct {
	policy AttributePolicy
}

// rewrite returns the URL to use, or ok false to drop it.
func (r cssURLRewriter) rewrite(url string) (string, bool) {
	return r.policy.Apply("img", "src", url)
}

// toAttributePolicy returns the rewriter as the attribute policy it applies.
func (r cssURLRewriter) toAttributePolicy() AttributePolicy {
	return r.policy
}

// Equal reports whether o rewrites URLs the same way.
func (r cssURLRewriter) Equal(o cssURLRewriter) bool {
	return attributePolicyEqual(r.policy, o.policy)
}

// A cssURLRewriterPolicy adapts a URL rewriter the caller supplied to an
// attribute policy.
type cssURLRewriterPolicy struct {
	rewriter func(string) string
}

func (p *cssURLRewriterPolicy) Apply(elementName, attributeName, value string) (string, bool) {
	rewritten := p.rewriter(value)
	// A rewriter that rejects a URL does so by returning the empty string, which
	// is not a URL, so the empty string becomes the rejection that stops a
	// joined policy rather than being passed on to the next one.
	return rewritten, rewritten != ""
}

// Equal reports whether o wraps the same rewriter.
func (p *cssURLRewriterPolicy) Equal(o AttributePolicy) bool {
	other, ok := o.(*cssURLRewriterPolicy)
	return ok && funcEqualString(p.rewriter, other.rewriter)
}

// funcEqualString reports whether two rewriters are the same function.  Go
// cannot compare function values, so the ones the library builds for its own
// schemas are package-level values that compare by identity; a closure the
// caller supplied compares by the address of the variable holding it, which
// distinguishes the ones the library builds from each other.
func funcEqualString(a, b func(string) string) bool {
	return &a == &b
}

// rejectAllCSSURLRewriter drops every URL it is given, which is how the schema's
// toAttributePolicy leaves URLs out of a style attribute.
func rejectAllCSSURLRewriter(url string) string {
	return ""
}
