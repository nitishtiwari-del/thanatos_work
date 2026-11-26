package sanitizer

// Kinds of HTML token.
type tokenKind int

const (
	// attrName is an HTML or XML attribute name consisting of characters
	// other than whitespace, '=' or specials.
	attrName tokenKind = iota
	// attrValue is an HTML value, possibly a quoted string.
	attrValue
	// qmarkMeta is an HTML bogus comment, XML prologue or processing
	// instruction like "<? content >".
	qmarkMeta
	// comment is an HTML or XML style comment, "<!-- for example -->".
	comment
	// directive is a directive such as a DOCTYPE declaration.
	directive
	// unescaped is raw text, for instance inside a script or xmp element.
	unescaped
	// qstring is a quoted string, which should not show up in well formed
	// HTML but may where there is an attribute value without a
	// corresponding name.
	qstring
	// tagBegin is the beginning of a tag, not to be confused with a start
	// tag: "<a" or "</a".  The rest of the tag is a series of attribute
	// names, values, and the tag end.
	tagBegin
	// tagEnd is the end of a tag: ">" or "/>".
	tagEnd
	// text is a block of text, either inside a tag or as element content.
	text
	// ignorable is ignorable whitespace.
	ignorable
	// serverCode is a server side script block a la php or jsp.
	serverCode
)

var tokenKindNames = [...]string{
	attrName:   "ATTRNAME",
	attrValue:  "ATTRVALUE",
	qmarkMeta:  "QMARKMETA",
	comment:    "COMMENT",
	directive:  "DIRECTIVE",
	unescaped:  "UNESCAPED",
	qstring:    "QSTRING",
	tagBegin:   "TAGBEGIN",
	tagEnd:     "TAGEND",
	text:       "TEXT",
	ignorable:  "IGNORABLE",
	serverCode: "SERVERCODE",
}

// String returns the token kind's name, as the original's enumeration did.
func (k tokenKind) String() string {
	if 0 <= int(k) && int(k) < len(tokenKindNames) {
		return tokenKindNames[k]
	}
	return "tokenKind(" + itoa(int(k)) + ")"
}

// A token: a kind and a half-open range of the input that it covers.
type token struct {
	start int
	end   int
	kind  tokenKind
}

// tokenInContextMatches reports whether the token's text in context is
// exactly match.
func (t token) tokenInContextMatches(context string, match string) bool {
	if t.end-t.start != len(match) {
		return false
	}
	return context[t.start:t.end] == match
}

// reclassify returns the token with a different kind, which is how the lexer
// turns a text token into an attribute name or value.
func reclassify(t token, kind tokenKind) token {
	return token{start: t.start, end: t.end, kind: kind}
}

// join returns the token covering a's start through b's end, of a's kind.
func joinTokens(a, b token) token {
	return token{start: a.start, end: b.end, kind: a.kind}
}
